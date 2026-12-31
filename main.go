package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"unicode/utf8"

	"charm.land/fang/v2"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"
)

// The build sets it from the Git tag: -ldflags "-X main.version=1.2.3".
var version = "dev"

func main() {
	if err := fang.Execute(context.Background(), command(), fang.WithVersion(version), fang.WithoutManpage(), fang.WithoutCompletions()); err != nil {
		os.Exit(1)
	}
}

func command() *cobra.Command {
	var file, voice, language, output, format, pack string
	var audio audioOptions
	var rate int
	var dry, lines bool
	root := &cobra.Command{
		Use:   "yap [flags] [text...]",
		Short: "Speak text or export an audio file.",
		Example: `  yap -v narrator "So here's what happened."
  yap -l de -o greeting.wav "good morning"
  yap -v missile -p -3 -o launch.wav "ready"
  yap --pack calls -o calls.zip "stand by" "ready"`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if voice == "?" {
				return listVoices(cmd, args)
			}
			if in, ok := cmd.InOrStdin().(*os.File); ok && !lines && len(args) == 0 && file == "" && term.IsTerminal(in.Fd()) {
				return cmd.Help()
			}
			if cmd.Flags().Changed("rate") && (rate < 80 || rate > 450) {
				return errors.New("rate must be 80–450 words per minute")
			}
			if pack != "" {
				if output == "" || format != "" || dry || lines {
					return errors.New("--pack needs -o and cannot use --format, --dry-run or --lines")
				}
				format = "wav"
			}
			codec, err := outputFormat(output, format)
			if err != nil {
				return err
			}
			if err := audio.validate(codec); err != nil {
				return err
			}
			ctx := cmd.Context()
			engine, target, err := resolve(ctx, voice, language, rate)
			if err != nil {
				return err
			}
			if pack != "" {
				ctx, stop := signal.NotifyContext(ctx, os.Interrupt)
				defer stop()
				return writePack(output, pack, cmd.OutOrStdout(), cmd.InOrStdin(), file, args, func(text string, w io.Writer) error {
					if target != "" {
						text, err = translate(ctx, target, text)
						if err != nil {
							return err
						}
					}
					return audio.export(ctx, engine, text, "-", "wav", w)
				})
			}
			return input(cmd.InOrStdin(), file, args, lines, func(text string) error {
				ctx, stop := signal.NotifyContext(ctx, os.Interrupt)
				defer stop()
				if err := ctx.Err(); err != nil {
					return err
				}
				if target != "" {
					translated, err := translate(ctx, target, text)
					if err != nil {
						return err
					}
					text = translated
				}
				if dry {
					_, err := fmt.Fprintln(cmd.OutOrStdout(), text)
					return err
				}
				if output == "" {
					if audio.pitch != 0 || audio.effect != "" || engine.name == "piper" || engine.name == "kokoro" || engine.name == "osp_host" {
						return audio.export(ctx, engine, text, "", "wav", nil)
					}
					return engine.speak(ctx, text, "")
				}
				return audio.export(ctx, engine, text, output, codec, cmd.OutOrStdout())
			})
		},
	}
	f := root.Flags()
	f.StringVarP(&voice, "voice", "v", "default", "Voice name, or ? to list voices")
	f.IntVarP(&rate, "rate", "r", 0, "Words per minute (80–450)")
	f.StringVarP(&file, "file", "f", "", "Read a UTF-8 file or - for stdin")
	f.StringVarP(&output, "output", "o", "", "Write audio to a file or - for stdout")
	f.StringVar(&pack, "pack", "", "Create a named Strudel ZIP from arguments or input lines")
	f.IntVarP(&audio.pitch, "pitch", "p", 0, "Shift pitch in semitones (-12 to 12)")
	f.StringVar(&format, "format", "", "wav, aiff, flac, mp3, ogg or opus")
	f.IntVar(&audio.hz, "sample-rate", 48000, "WAV or AIFF sample rate in Hz")
	f.IntVar(&audio.bits, "bit-depth", 24, "WAV or AIFF PCM depth (16 or 24)")
	f.BoolVar(&audio.trim, "trim", false, "Trim leading and trailing silence on export")
	f.BoolVar(&audio.normalize, "normalize", false, "Normalize exported speech to -16 LUFS")
	f.StringVarP(&audio.effect, "effect", "e", "", "Add an effect: station (loudspeaker)")
	f.StringVarP(&language, "language", "l", "", "Translate to an ISO language code")
	f.BoolVar(&dry, "dry-run", false, "Print the final text without speaking")
	f.BoolVar(&lines, "lines", false, "Speak each nonempty line as it arrives")
	root.MarkFlagsMutuallyExclusive("lines", "output")
	root.CompletionOptions.DisableDefaultCmd = true
	return root
}

func input(stdin io.Reader, file string, args []string, lines bool, emit func(string) error) error {
	if file != "" && len(args) > 0 {
		return errors.New("use either -f or text arguments")
	}
	if len(args) > 0 {
		stdin = strings.NewReader(strings.Join(args, " "))
	} else if file != "" && file != "-" {
		f, err := os.Open(file)
		if err != nil {
			return err
		}
		defer f.Close()
		stdin = f
	}
	process := func(text string) error {
		if !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
			return errors.New("expected UTF-8 text without NUL bytes")
		}
		return emit(text)
	}
	if !lines {
		data, err := io.ReadAll(stdin)
		if err != nil {
			return err
		}
		text := strings.TrimSpace(string(data))
		if text == "" {
			return errors.New("expected nonempty text")
		}
		return process(text)
	}
	s := bufio.NewScanner(stdin)
	s.Buffer(nil, 1<<20)
	for n := 1; s.Scan(); n++ {
		if text := strings.TrimSpace(s.Text()); text != "" {
			if err := process(text); err != nil {
				return fmt.Errorf("line %d: %w", n, err)
			}
		}
	}
	return s.Err()
}
