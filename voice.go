package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/text/language"
)

type engine struct {
	name          string
	args          []string
	model         string
	pack          packVoice
	speaker, rate int
}

//go:embed voice-packs.json
var catalog []byte

type packVoice struct{ Path, Model, Config string }

var packs map[string]packVoice

func init() {
	if err := json.Unmarshal(catalog, &packs); err != nil {
		panic(err)
	}
}

var presets = []struct {
	name, speaker, variant, accent, native string
	pitch, rate                            int
}{
	{"narrator", "p226", "m3", "en-gb-x-rp", "Daniel", 45, 178},
	{"story", "p225", "f3", "en-gb", "Serena", 51, 160},
	{name: "news", speaker: "p232", rate: 170},
	{name: "guide", speaker: "p228", rate: 155},
	{"missile", "", "m3", "en-us", "", 38, 155},
	{"hal", "", "m2", "en-us", "", 24, 125},
	{"klatt", "", "klatt", "en-us", "", 50, 145},
	{"hush", "", "whisper", "en-us", "", 45, 150},
	{"intercom", "", "announcer", "en-us", "", 46, 165},
	{"probe", "", "anikaRobot", "en-us", "", 72, 180},
	{"mainframe", "", "robosoft3", "en-us", "", 33, 115},
}

func speakers(model string) (map[string]int, error) {
	var cfg struct {
		IDs map[string]int `json:"speaker_id_map"`
	}
	data, err := os.ReadFile(model + ".json")
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	if len(cfg.IDs) == 0 {
		return nil, fmt.Errorf("missing VCTK speaker IDs in %s.json", model)
	}
	return cfg.IDs, nil
}

func neural(model, voice string, rate int) (engine, error) {
	if model == "" {
		return engine{}, fmt.Errorf("voice %q needs Piper and YAP_VCTK_MODEL; enter the Nix shell", voice)
	}
	ids, err := speakers(model)
	if err != nil {
		return engine{}, err
	}
	id, ok := ids[voice]
	if !ok {
		return engine{}, fmt.Errorf("unknown VCTK speaker %q; run yap -v '?'", voice)
	}
	return engine{name: "piper", model: model, speaker: id, rate: rate}, nil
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

func listVoices(cmd *cobra.Command, _ []string) error {
	w := cmd.OutOrStdout()
	var native []byte
	var ids map[string]int
	var names []string
	var err error
	model := os.Getenv("YAP_VCTK_MODEL")
	if runtime.GOOS == "darwin" {
		native, err = appleVoices(cmd.Context())
		if err != nil {
			return err
		}
	}
	if model != "" {
		ids, err = speakers(model)
		if err != nil {
			return err
		}
		fmt.Fprintln(w, "default      narrator")
	} else if runtime.GOOS == "darwin" {
		fmt.Fprintln(w, "default      macOS say")
	} else {
		fmt.Fprintln(w, "default      eSpeak NG")
	}
	if _, err := exec.LookPath("espeak-ng"); err == nil || (model == "" && runtime.GOOS != "darwin") {
		names, err = variants(cmd.Context())
		if err != nil {
			return err
		}
	}
	for _, p := range presets {
		if _, ok := ids[p.speaker]; ok {
			fmt.Fprintf(w, "%-12s Piper %s · en-GB · %d wpm\n", p.name, p.speaker, p.rate)
		} else if p.native != "" && appleName(native, p.native) != "" {
			fmt.Fprintf(w, "%-12s say %s · %d wpm\n", p.name, p.native, p.rate)
		} else if slices.Contains(names, p.variant) {
			fmt.Fprintf(w, "%-12s eSpeak %s+%s · %d wpm\n", p.name, p.accent, p.variant, p.rate)
		}
	}
	if model != "" {
		for _, key := range slices.Sorted(maps.Keys(packs)) {
			fmt.Fprintf(w, "piper:%-8s %s\n", key, strings.TrimSuffix(filepath.Base(packs[key].Path), ".onnx"))
		}
	}
	for _, key := range slices.Sorted(maps.Keys(ids)) {
		fmt.Fprintln(w, "piper:"+key)
	}
	for _, name := range names {
		fmt.Fprintln(w, "espeak:"+name)
	}
	_, err = w.Write(native)
	return err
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
	model := os.Getenv("YAP_VCTK_MODEL")
	if model != "" && voice == "default" && code != "" {
		key := strings.ToLower(code)
		if _, ok := packs[key]; !ok {
			key = target
		}
		if _, ok := packs[key]; ok && key != "en" {
			voice = "piper:" + key
		}
	}
	if model != "" && voice == "default" && (code == "" || target == "en") {
		voice = "narrator"
	}
	if speaker, ok := strings.CutPrefix(voice, "piper:"); ok {
		if pack, ok := packs[speaker]; ok && model != "" {
			if target != "" && target != speaker[:2] {
				return engine{}, "", fmt.Errorf("voice %q does not support %s", voice, code)
			}
			if speaker == "en" {
				e, err := neural(model, "p226", rate)
				return e, target, err
			}
			return engine{name: "piper", model: filepath.Join(filepath.Dir(model), filepath.Base(pack.Path)), rate: rate, pack: pack}, target, nil
		}
		if code != "" && target != "en" {
			return engine{}, "", fmt.Errorf("VCTK speakers only support English")
		}
		e, err := neural(model, speaker, rate)
		return e, target, err
	}
	if voice == "default" && runtime.GOOS == "darwin" && code == "" {
		return apple(voice, rate)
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
			if p.speaker != "" && (model != "" || p.variant == "") && (code == "" || target == "en") {
				e, err := neural(model, p.speaker, rate)
				return e, target, err
			}
			if p.variant == "" {
				return engine{}, "", fmt.Errorf("voice %q only supports English", voice)
			}
			if code == "" {
				lang = p.accent
				if p.native != "" && runtime.GOOS == "darwin" {
					out, err := appleVoices(ctx)
					if err != nil {
						return engine{}, "", err
					}
					if name := appleName(out, p.native); name != "" {
						return apple(name, rate)
					}
				}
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
			return engine{}, "", fmt.Errorf("unknown variant %q; run yap -v '?'", variant)
		}
		lang += "+" + variant
	} else if voice != "default" {
		if runtime.GOOS == "darwin" {
			out, err := appleVoices(ctx)
			if err != nil {
				return engine{}, "", err
			}
			name := appleName(out, voice)
			if name == "" {
				return engine{}, "", fmt.Errorf("voice %q is not installed; run yap -v '?'", voice)
			}
			e, _, err := apple(name, rate)
			return e, target, err
		}
		return engine{}, "", fmt.Errorf("voice %q unavailable for this language; run yap -v '?'", voice)
	}
	if rate != 0 {
		args = append(args, "-s", strconv.Itoa(rate))
	}
	return engine{name: "espeak-ng", args: append(args, "-v", lang, "--stdin")}, target, nil
}

func appleVoices(ctx context.Context) ([]byte, error) {
	return exec.CommandContext(ctx, "say", "-v", "?").Output()
}

func appleName(out []byte, voice string) string {
	for line := range strings.SplitSeq(string(out), "\n") {
		fields := strings.Fields(strings.SplitN(line, "#", 2)[0])
		if len(fields) > 1 && strings.EqualFold(strings.Join(fields[:len(fields)-1], " "), voice) {
			return strings.Join(fields[:len(fields)-1], " ")
		}
	}
	return ""
}

func apple(voice string, rate int) (engine, string, error) {
	var args []string
	if voice != "default" {
		args = append(args, "-v", voice)
	}
	if rate != 0 {
		args = append(args, "-r", strconv.Itoa(rate))
	}
	return engine{name: "say", args: args}, "", nil
}

func (e engine) speak(ctx context.Context, text, path string) error {
	if e.name == "piper" {
		req := request{Text: text, Output: path, Model: e.model, Speaker: e.speaker, Rate: e.rate, Pack: e.pack}
		_, err := infer(ctx, req)
		return err
	}
	args := e.args
	if path != "" {
		switch e.name {
		case "say":
			args = append(args, "-o", path)
		default:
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
