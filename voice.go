package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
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
	style         string
	pack          string
	clone         string
	speaker, rate int
}

// A plus sign selects an eSpeak variant. Other styles mix Kokoro voices.
var classics = []struct {
	name, native, style string
	pitch, rate         int
}{
	{"brian", "", "bm_george bm_daniel", 0, 177},
	{"google", "", "af_sarah af_kore", 0, 151},
	{"jessie", "", "af_bella af_jessica", 0, 192},
	{"influencer", "", "am_puck am_liam", 0, 184},
	{"trickster", "", "+Tweaky", 78, 198},
	{"serious", "", "am_fenrir am_onyx", 0, 148},
	{"daniel", "Daniel", "bm_daniel", 0, 185},
	{"samantha", "Samantha", "af_sarah", 0, 165},
	{"siri", "Siri", "af_heart af_river", 0, 162},
	{"fred", "Fred", "+klatt3", 34, 143},
	{"victoria", "Victoria", "+klatt4", 68, 151},
	{"air", "Whisper", "+whisper", 34, 118},
	{"paul", "", "+paul", 48, 160},
	{"sam", "", "+robosoft", 42, 157},
	{"anna", "", "+f2", 52, 165},
	{"bonzi", "", "+robosoft2", 60, 168},
	{"peedy", "", "+f5", 83, 186},
	{"merlin", "", "+grandpa", 39, 140},
	{"mike", "", "+Mike", 48, 159},
	{"crystal", "", "af_aoede af_sarah", 0, 157},
	{"eric", "", "am_eric", 0, 163},
	{"joey", "", "am_michael am_eric", 0, 176},
	{"amy", "", "bf_emma bf_alice", 0, 167},
	{"adam", "", "am_adam am_michael", 0, 155},
	{"rachel", "", "af_heart af_bella", 0, 163},
	{"alloy", "", "af_alloy", 0, 165},
	{"echo", "", "am_echo", 0, 165},
	{"fable", "", "bm_fable", 0, 165},
	{"onyx", "", "am_onyx", 0, 165},
	{"nova", "", "af_nova", 0, 165},
	{"shimmer", "", "af_nicole af_nova", 0, 170},
	{"jenny", "", "af_heart af_sarah", 0, 169},
	{"aria", "", "af_bella af_river", 0, 166},
	{"wavenet", "", "af_kore", 0, 160},
	{"gemini", "", "af_aoede", 0, 166},
	{"cartesia", "", "am_liam am_michael", 0, 174},
	{"deepgram", "", "af_sky af_heart", 0, 171},
}

var aliases = map[string]string{
	"chesssimp": "brian", "tiktok": "jessie", "tiktok-female": "jessie",
	"dectalk": "paul", "moonbase": "paul", "satisfaction": "fred",
	"satisfaction-female": "victoria", "mlg": "daniel",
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

func macinTalk(ctx context.Context) (map[string]string, error) {
	root := os.Getenv("YAP_MACINTALK")
	if root == "" || runtime.GOOS != "linux" {
		return nil, nil
	}
	out, err := exec.CommandContext(ctx, "osp_host", "--list", root).Output()
	if err != nil {
		return nil, fmt.Errorf("list MacinTalk voices: %w", err)
	}
	voices := make(map[string]string)
	for line := range strings.SplitSeq(string(out), "\n") {
		id, _, _ := strings.Cut(line, "\t")
		if id == "mtk3:Whisper" || id == "mtk3:Fred" || id == "gala:Victoria" {
			_, name, _ := strings.Cut(id, ":")
			voices[name] = id
		}
	}
	return voices, nil
}

func listVoices(cmd *cobra.Command, _ []string) error {
	w := cmd.OutOrStdout()
	var native []byte
	var ids map[string]int
	var names []string
	mac, err := macinTalk(cmd.Context())
	if err != nil {
		return err
	}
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
	for _, p := range classics {
		source := "Kokoro: " + p.style + " (approx.)"
		switch {
		case p.native != "" && appleName(native, p.native) != "":
			source = "say " + p.native
		case mac[p.native] != "":
			source = "MacinTalk " + p.native
		case strings.HasPrefix(p.style, "+"):
			if !slices.Contains(names, p.style[1:]) {
				continue
			}
			source = "eSpeak " + p.style + " (approx.)"
		case os.Getenv("YAP_KOKORO") == "":
			continue
		}
		if p.name == "air" && !strings.HasSuffix(source, " (approx.)") {
			source += " (approx.)"
		}
		fmt.Fprintf(w, "%-12s %s · %d wpm\n", p.name, source, p.rate)
	}
	if os.Getenv("YAP_POCKET") != "" {
		fmt.Fprintln(w, "sbb          Pocket TTS clone · German")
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
	if lower := strings.ToLower(code); lower == "ch" || strings.HasPrefix(lower, "ch-") {
		return engine{}, "", errors.New("no Swiss German translator yet; write dialect text and use -v piper:ch")
	}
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
	if alias := aliases[strings.ToLower(voice)]; alias != "" {
		voice = alias
	}
	for _, p := range classics {
		if !strings.EqualFold(voice, p.name) {
			continue
		}
		if rate == 0 {
			rate = p.rate
		}
		if p.native != "" && runtime.GOOS == "darwin" {
			out, err := appleVoices(ctx)
			if err != nil {
				return engine{}, "", err
			}
			if name := appleName(out, p.native); name != "" {
				e, _, err := apple(name, rate)
				return e, target, err
			}
		}
		if target != "" && target != "en" {
			return engine{}, "", fmt.Errorf("%s only supports English", voice)
		}
		if p.native != "" {
			mac, err := macinTalk(ctx)
			if err != nil {
				return engine{}, "", err
			}
			if id := mac[p.native]; id != "" {
				// The host maps its 0–100 slider exponentially to 60–900 wpm.
				slider := math.Round(100 * math.Log(float64(rate)/60) / math.Log(15))
				return engine{name: "osp_host", args: []string{"--render", "--config", os.Getenv("YAP_MACINTALK"), "--voice", id, "--rate", strconv.Itoa(int(slider)), "--input", "-"}}, target, nil
			}
		}
		if strings.HasPrefix(p.style, "+") {
			return engine{name: "espeak-ng", args: []string{"-v", "en-us" + p.style, "-p", strconv.Itoa(p.pitch), "-s", strconv.Itoa(rate), "--stdin"}}, target, nil
		}
		if os.Getenv("YAP_KOKORO") == "" {
			return engine{}, "", fmt.Errorf("%s needs Kokoro; enter the Nix shell", voice)
		}
		return engine{name: "kokoro", style: p.style, rate: rate}, target, nil
	}
	if strings.EqualFold(voice, "sbb") {
		if os.Getenv("YAP_POCKET") == "" {
			return engine{}, "", errors.New("sbb needs Pocket TTS; enter the Nix shell")
		}
		if target != "" && target != "de" {
			return engine{}, "", errors.New("sbb only supports German")
		}
		if rate != 0 {
			return engine{}, "", errors.New("sbb has a fixed rate")
		}
		return engine{name: "pocket", clone: "sbb"}, target, nil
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
			return engine{name: "piper", model: filepath.Join(filepath.Dir(model), filepath.Base(pack.Path)), rate: rate, pack: speaker}, target, nil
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
	if e.name == "piper" || e.name == "kokoro" || e.name == "pocket" {
		pack := packs[e.pack]
		req := request{Text: text, Output: path, Model: e.model, Speaker: e.speaker, Rate: e.rate, Pack: pack.Model + pack.Config, Code: e.pack, Style: e.style, Clone: e.clone}
		_, err := infer(ctx, req)
		return err
	}
	args := e.args
	if path != "" {
		switch e.name {
		case "say":
			args = append(args, "-o", path)
		case "osp_host":
			args = append(args, "--output", path)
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
