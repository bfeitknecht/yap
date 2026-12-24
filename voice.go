package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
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
}

func listVoices(cmd *cobra.Command) error {
	w := cmd.OutOrStdout()
	if runtime.GOOS == "darwin" {
		fmt.Fprintln(w, "default      macOS say")
	} else {
		fmt.Fprintln(w, "default      eSpeak NG")
	}
	for _, p := range presets {
		fmt.Fprintf(w, "%-12s eSpeak NG preset (%s)\n", p.name, p.variant)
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
	for _, p := range presets {
		if voice == p.name {
			lang += "+" + p.variant
			args = []string{"-p", strconv.Itoa(p.pitch)}
			if rate == 0 {
				rate = p.rate
			}
			break
		}
	}
	if voice != "default" && len(args) == 0 {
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
