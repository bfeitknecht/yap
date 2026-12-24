package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"charm.land/fang/v2"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"
)

func main() {
	if err := fang.Execute(context.Background(), command(), fang.WithoutManpage(), fang.WithNotifySignal(os.Interrupt)); err != nil {
		os.Exit(1)
	}
}

func command() *cobra.Command {
	var file, voice, language, output, format string
	var rate int
	var dry bool
	root := &cobra.Command{
		Use:   "yap [flags] [text...]",
		Short: "Speak text or export an audio file.",
		Example: `  yap -v droid "roger roger"
  yap -l de -o greeting.wav "good morning"
  yap -f note.txt -r 160`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if voice == "?" {
				return listVoices(cmd)
			}
			if in, ok := cmd.InOrStdin().(*os.File); ok && len(args) == 0 && file == "" && term.IsTerminal(in.Fd()) {
				return cmd.Help()
			}
			if cmd.Flags().Changed("rate") && (rate < 80 || rate > 450) {
				return errors.New("rate must be 80–450 words per minute")
			}
			codec, err := outputFormat(output, format)
			if err != nil {
				return err
			}
			ctx := cmd.Context()
			engine, target, err := resolve(ctx, voice, language, rate)
			if err != nil {
				return err
			}
			text, err := input(cmd.InOrStdin(), file, args)
			if err != nil {
				return err
			}
			if target != "" {
				text, err = translate(ctx, target, text)
				if err != nil {
					return err
				}
			}
			if dry {
				_, err = fmt.Fprintln(cmd.OutOrStdout(), text)
				return err
			}
			if output == "" {
				return engine.speak(ctx, text, "")
			}
			return export(ctx, engine, text, output, codec, cmd.OutOrStdout())
		},
	}
	f := root.Flags()
	f.StringVarP(&voice, "voice", "v", "default", "Voice name, or ? to list voices")
	f.IntVarP(&rate, "rate", "r", 0, "Words per minute (80–450)")
	f.StringVarP(&file, "file", "f", "", "Read a UTF-8 file or - for stdin")
	f.StringVarP(&output, "output", "o", "", "Write audio to a file or - for stdout")
	f.StringVar(&format, "format", "", "wav, aiff, flac, mp3, ogg or opus")
	f.StringVarP(&language, "language", "l", "", "Translate to an ISO language code")
	f.BoolVar(&dry, "dry-run", false, "Print the final text without speaking")
	root.AddCommand(&cobra.Command{Use: "voices", Short: "List local voices and presets.", Args: cobra.NoArgs, RunE: func(c *cobra.Command, _ []string) error { return listVoices(c) }})
	return root
}

func input(stdin io.Reader, file string, args []string) (string, error) {
	if file != "" && len(args) > 0 {
		return "", errors.New("use either -f or text arguments")
	}
	var text string
	if len(args) > 0 {
		text = strings.Join(args, " ")
	} else {
		if file != "" && file != "-" {
			f, err := os.Open(file)
			if err != nil {
				return "", err
			}
			defer f.Close()
			stdin = f
		}
		data, err := io.ReadAll(stdin)
		if err != nil {
			return "", err
		}
		text = string(data)
	}
	text = strings.TrimSpace(text)
	if text == "" || !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
		return "", errors.New("expected nonempty UTF-8 text")
	}
	return text, nil
}
