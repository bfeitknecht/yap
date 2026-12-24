package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/text/language"
)

type engine struct {
	name string
	args []string
}

var presets = []struct {
	name, variant string
	pitch, rate   int
}{
	{"droid", "UniRobot", 75, 195},
	{"missile", "m3", 38, 155},
	{"hal", "m2", 24, 125},
	{"klatt", "klatt", 50, 145},
	{"hush", "whisper", 45, 150},
	{"intercom", "announcer", 46, 165},
	{"probe", "anikaRobot", 72, 180},
	{"mainframe", "robosoft3", 33, 115},
}

func voiceCommand() *cobra.Command {
	var all bool
	cmd := &cobra.Command{
		Use: "voices", Short: "List local voices and presets.", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return listVoices(cmd, all) },
	}
	cmd.Flags().BoolVarP(&all, "all", "a", false, "Include installed eSpeak NG variants")
	return cmd
}

func variants(ctx context.Context) ([]string, error) {
	out, err := exec.CommandContext(ctx, "espeak-ng", "--voices=variant").Output()
	if err != nil {
		return nil, fmt.Errorf("list eSpeak NG variants: %w", err)
	}
	var names []string
	for line := range strings.SplitSeq(string(out), "\n") {
		_, file, ok := strings.Cut(line, "!v/")
		if !ok {
			continue
		}
		name, _, _ := strings.Cut(file, " (")
		names = append(names, strings.TrimSpace(name))
	}
	slices.Sort(names)
	return names, nil
}

func listVoices(cmd *cobra.Command, all bool) error {
	w := cmd.OutOrStdout()
	if runtime.GOOS == "darwin" {
		fmt.Fprintln(w, "default      macOS say")
	} else {
		fmt.Fprintln(w, "default      eSpeak NG")
	}
	if _, err := exec.LookPath("espeak-ng"); err == nil || all || runtime.GOOS != "darwin" {
		names, err := variants(cmd.Context())
		if err != nil {
			return err
		}
		for _, p := range presets {
			if slices.Contains(names, p.variant) {
				fmt.Fprintf(w, "%-12s eSpeak NG preset (%s, %d wpm)\n", p.name, p.variant, p.rate)
			}
		}
		if all {
			for _, name := range names {
				fmt.Fprintln(w, "espeak:"+name)
			}
		}
	}
	if runtime.GOOS == "darwin" {
		c := exec.CommandContext(cmd.Context(), "say", "-v", "?")
		c.Stdout = w
		c.Stderr = cmd.ErrOrStderr()
		return c.Run()
	}
	return nil
}

func resolve(ctx context.Context, voice, code string, rate int) (engine, string, error) {
	var target string
	lang := "en-us"
	if code != "" {
		tag, err := language.Parse(code)
		base, _ := tag.Base()
		if err != nil || len(code) < 2 || (len(code) != 2 && (len(code) != 5 || code[2] != '-')) || len(base.String()) != 2 {
			return engine{}, "", fmt.Errorf("invalid language %q", code)
		}
		target = base.String()
		lang = strings.ToLower(tag.String())
		if target == "zh" {
			lang = "cmn"
		}
	}
	if voice == "hawking" {
		return engine{}, "", fmt.Errorf("the original Hawking engine is unavailable; klatt is a separate preset")
	}
	if voice == "default" && runtime.GOOS == "darwin" && code == "" {
		return apple(ctx, voice, rate)
	}
	var args []string
	var variant string
	for _, p := range presets {
		if voice == p.name {
			variant = p.variant
			args = []string{"-p", strconv.Itoa(p.pitch)}
			if rate == 0 {
				rate = p.rate
			}
			break
		}
	}
	if name, ok := strings.CutPrefix(voice, "espeak:"); ok {
		variant = name
	}
	if variant != "" {
		names, err := variants(ctx)
		if err != nil {
			return engine{}, "", err
		}
		if !slices.Contains(names, variant) {
			return engine{}, "", fmt.Errorf("unknown variant %q; run yap voices --all", variant)
		}
		lang += "+" + variant
	} else if voice != "default" {
		if runtime.GOOS == "darwin" && code == "" {
			return apple(ctx, voice, rate)
		}
		return engine{}, "", fmt.Errorf("voice %q unavailable for this language; run yap voices", voice)
	}
	if rate != 0 {
		args = append(args, "-s", strconv.Itoa(rate))
	}
	return engine{"espeak-ng", append(args, "-v", lang, "--stdin")}, target, nil
}

func doctor(cmd *cobra.Command, _ []string) error {
	tools := []string{"espeak-ng", "ffmpeg"}
	if runtime.GOOS == "darwin" {
		tools = append(tools, "say")
	}
	missing := false
	for _, tool := range tools {
		path, err := exec.LookPath(tool)
		if err != nil {
			missing = true
			path = "missing"
		}
		fmt.Fprintf(cmd.OutOrStdout(), "%-12s %s\n", tool, path)
	}
	if missing {
		return fmt.Errorf("install missing tools or enter the Nix shell")
	}
	return nil
}

func apple(ctx context.Context, voice string, rate int) (engine, string, error) {
	var args []string
	if voice != "default" {
		out, err := exec.CommandContext(ctx, "say", "-v", "?").Output()
		if err != nil {
			return engine{}, "", err
		}
		found := false
		for line := range strings.SplitSeq(string(out), "\n") {
			fields := strings.Fields(strings.SplitN(line, "#", 2)[0])
			if len(fields) > 1 && strings.EqualFold(strings.Join(fields[:len(fields)-1], " "), voice) {
				args = append(args, "-v", strings.Join(fields[:len(fields)-1], " "))
				found = true
				break
			}
		}
		if !found {
			return engine{}, "", fmt.Errorf("voice %q is not installed; run yap voices", voice)
		}
	}
	if rate != 0 {
		args = append(args, "-r", strconv.Itoa(rate))
	}
	return engine{"say", args}, "", nil
}

func (e engine) speak(ctx context.Context, text, path string) error {
	args := e.args
	if path != "" {
		if e.name == "say" {
			args = append(args, "-o", path)
		} else {
			args = append(args, "-w", path)
		}
	}
	c := exec.CommandContext(ctx, e.name, args...)
	c.Stdin = strings.NewReader(text + "\n")
	c.Stderr = os.Stderr
	if err := c.Run(); err != nil {
		return fmt.Errorf("%s: %w", e.name, err)
	}
	return nil
}
