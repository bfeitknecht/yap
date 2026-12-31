package main

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestLines(t *testing.T) {
	r, w := io.Pipe()
	defer w.Close()
	defer r.Close()
	first := make(chan string, 1)
	done := make(chan error, 1)
	go func() { done <- input(r, "", nil, true, func(text string) error { first <- text; return nil }) }()
	if _, err := io.WriteString(w, "\n  ready \r\n"); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-first:
		if got != "ready" {
			t.Fatalf("first line: %q", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("waited for EOF")
	}
	w.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	out, err := run(t, "first\n\nlast", "--lines", "--dry-run")
	if err != nil || out != "first\nlast\n" {
		t.Fatal(out, err)
	}
	if _, err := run(t, "test", "--lines", "-o", "-", "--dry-run"); err == nil {
		t.Fatal("allowed multiple clips on stdout")
	}
}

func run(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	c := command()
	c.SilenceErrors = true
	c.SilenceUsage = true
	c.SetArgs(args)
	c.SetIn(strings.NewReader(stdin))
	var out bytes.Buffer
	c.SetOut(&out)
	err := c.ExecuteContext(t.Context())
	return out.String(), err
}

func TestInput(t *testing.T) {
	file := filepath.Join(t.TempDir(), "text")
	if err := os.WriteFile(file, []byte("a b\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{}, {"a", "b"}, {"-f", file}, {"-f", "-"}} {
		out, err := run(t, "a b\n", append([]string{"--dry-run"}, args...)...)
		if err != nil || out != "a b\n" {
			t.Fatalf("%v: %q, %v", args, out, err)
		}
	}
	for _, args := range [][]string{{"-f", file, "b"}, {"-r", "0", "b"}, {"-v", "missing-voice", "a"}, {"-l", "!!", "a"}, {"-o", "out.bad", "a"}, {"-f", "-"}} {
		out, err := run(t, "", append([]string{"--dry-run"}, args...)...)
		if err == nil || out != "" {
			t.Fatalf("%v: %q, %v", args, out, err)
		}
	}
}

func TestTranslation(t *testing.T) {
	if os.Getenv("YAP_TRANSLATION") == "" {
		t.Skip("enter the Nix shell")
	}
	out, err := run(t, "hello\nThis is a test.\n", "--language", "de", "--lines", "--dry-run")
	if err != nil || out != "Hallo\nDas ist ein Test.\n" {
		t.Fatalf("%q, %v", out, err)
	}
	out, err = run(t, "hello", "-l", "de", "-o", "-")
	if err != nil || !strings.HasPrefix(out, "RIFF") || len(out) < 1000 {
		t.Fatalf("German WAV: %d bytes, %v", len(out), err)
	}
}

func TestClassics(t *testing.T) {
	if os.Getenv("YAP_KOKORO") == "" {
		t.Skip("enter the Nix shell")
	}
	for _, name := range []string{"chesssimp", "google", "tiktok", "influencer", "air", "satisfaction", "victoria", "sam", "paul"} {
		out, err := run(t, "The next move is yours.", "-v", name, "-o", "-")
		if err != nil || !strings.HasPrefix(out, "RIFF") || len(out) < 1000 {
			t.Fatalf("%s: %d bytes, %v", name, len(out), err)
		}
	}
	e, _, err := resolve(t.Context(), "brian", "en", 211)
	if err != nil || e.rate != 211 || !strings.HasPrefix(e.style, "bm_") {
		t.Fatal(e, err)
	}
	if _, _, err := resolve(t.Context(), "jessie", "de", 0); err == nil {
		t.Fatal("used English voice for German")
	}
}

func TestStation(t *testing.T) {
	c := exec.Command(os.Getenv("YAP_PYTHON"), "-I", "-c", worker[:strings.Index(worker, "\nwith socket.")]+`
import sys
for text in sys.argv[1:]:
    print(words(text))`, "IR17 nach Neuchâtel, Abfahrt 8:04 Uhr, Gleis 3.", "S23 um 12.00 Uhr nach Biel/Bienne, ca. 1 Uhr.")
	if os.Getenv("YAP_PYTHON") == "" {
		t.Skip("enter the Nix shell")
	}
	got, err := c.Output()
	want := "Interregio siebzehn nach Nöschatell, Abfahrt acht Uhr null vier, Gleis drei.\nS dreiundzwanzig um zwölf Uhr null null nach Biel, zirka ein Uhr.\n"
	if err != nil || string(got) != want {
		t.Fatalf("%q, %v", got, err)
	}
	if os.Getenv("YAP_SBB") == "" {
		t.Skip("YAP_SBB is not set")
	}
	for _, args := range [][]string{{}, {"-r", "150"}} {
		out, err := run(t, "Abfahrt um 8:04 Uhr nach Neuchâtel.", append(args, "-v", "sbb", "-o", "-")...)
		if err != nil || !strings.HasPrefix(out, "RIFF") || len(out) < 1000 {
			t.Fatalf("%v: %d bytes, %v", args, len(out), err)
		}
	}
	if _, err := run(t, "a", "-l", "fr", "-v", "sbb", "--dry-run"); err == nil {
		t.Fatal("accepted French")
	}
}

func TestPresetVoices(t *testing.T) {
	t.Setenv("YAP_VCTK_MODEL", "")
	for _, p := range presets {
		if p.variant == "" {
			continue
		}
		e, _, err := resolve(t.Context(), p.name, "", 0)
		if err != nil {
			t.Fatal(err)
		}
		if e.name == "say" {
			if !slices.Contains(e.args, p.native) {
				t.Errorf("%s: wrong native voice: %v", p.name, e.args)
			}
			continue
		}
		if !slices.Contains(e.args, p.accent+"+"+p.variant) {
			t.Errorf("%s: wrong accent: %v", p.name, e.args)
		}
		e.args = append(e.args, "-q")
		if err := e.speak(t.Context(), "hello", ""); err != nil {
			t.Errorf("%s: %v", p.name, err)
		}
	}
}

func TestNeuralVoices(t *testing.T) {
	model := os.Getenv("YAP_VCTK_MODEL")
	if model == "" {
		t.Skip("Piper is not available on this platform")
	}
	ids, err := speakers(model)
	if err != nil || len(ids) != 109 {
		t.Fatalf("VCTK speakers: %d, %v", len(ids), err)
	}
	for _, name := range []string{"default", "narrator", "story", "news", "guide", "piper:p226"} {
		e, _, err := resolve(t.Context(), name, "", 190)
		if err != nil || e.name != "piper" || e.rate != 190 {
			t.Fatal(name, e, err)
		}
		if (name == "default" || name == "narrator" || name == "piper:p226") && e.speaker != 95 {
			t.Fatal(name, e)
		}
	}
	for _, code := range []string{"de", "fr", "ja", "es-MX", "en-US"} {
		e, _, err := resolve(t.Context(), "default", code, 0)
		if err != nil || e.name != "piper" || e.pack != strings.ToLower(code) {
			t.Fatal(code, e, err)
		}
	}
	for _, name := range []string{"piper:ch", "piper:ch-be"} {
		e, _, err := resolve(t.Context(), name, "", 0)
		if err != nil || "piper:"+e.pack != name {
			t.Fatal(name, e, err)
		}
	}
	if _, _, err := resolve(t.Context(), "default", "ch", 0); err == nil || !strings.Contains(err.Error(), "piper:ch") {
		t.Fatal("expected the Swiss German voice hint", err)
	}
	for _, name := range []string{"piper:p999", "scot"} {
		if _, _, err := resolve(t.Context(), name, "", 0); err == nil {
			t.Fatalf("unexpected voice %s", name)
		}
	}
	if _, _, err := resolve(t.Context(), "piper:p226", "fr", 0); err == nil {
		t.Fatal("used an English model for French")
	}
}

func TestNarration(t *testing.T) {
	voices := []byte("Daniel              en_GB    # Hello\nFiona (Enhanced)    en_GB    # Hello\n")
	if appleName(voices, "daniel") != "Daniel" || appleName(voices, "Fiona") != "" {
		t.Fatal("expected exact installed names")
	}
	e, target, err := resolve(t.Context(), "narrator", "de", 193)
	if err != nil || target != "de" || !slices.Contains(e.args, "de+m3") || !slices.Contains(e.args, "193") {
		t.Fatal(e, target, err)
	}
}

func TestVariants(t *testing.T) {
	out, err := run(t, "", "-v", "?")
	if err != nil || !strings.Contains(out, "espeak:UniRobot\n") {
		t.Fatalf("%q, %v", out, err)
	}
	if text, err := run(t, "", "--dry-run", "voices", "completion", "doctor"); err != nil || text != "voices completion doctor\n" {
		t.Fatalf("expected plain text: %q, %v", text, err)
	}
	for _, voice := range []string{"espeak:UniRobot", "espeak:not-a-voice"} {
		out, err = run(t, "", "--dry-run", "-v", voice, "hello")
		if voice == "espeak:UniRobot" && (err != nil || out != "hello\n") {
			t.Fatal(out, err)
		}
		if voice != "espeak:UniRobot" && err == nil {
			t.Fatal("accepted an unknown voice")
		}
	}
}

func TestExport(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "silence.wav")
	if out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "anullsrc", "-t", "0.1", source).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for format, magic := range map[string]string{"wav": "RIFF", "aiff": "FORM", "flac": "fLaC", "mp3": "ID3", "ogg": "OggS", "opus": "OggS"} {
		var buf bytes.Buffer
		a := audioOptions{hz: 48000, bits: 24, pitch: 3}
		if err := a.encode(t.Context(), source, "-", format, &buf); err != nil {
			t.Fatal(err)
		}
		if !bytes.HasPrefix(buf.Bytes(), []byte(magic)) {
			t.Errorf("invalid %s header", format)
		}
	}
}

func TestPack(t *testing.T) {
	var out bytes.Buffer
	err := writePack("-", "calls", &out, strings.NewReader("first\n\nsecond\n"), "", nil, func(text string, w io.Writer) error { _, err := io.WriteString(w, text); return err })
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(out.Bytes()), int64(out.Len()))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"calls-000.wav": "first", "calls-001.wav": "second", "strudel.json": `{"calls":["calls-000.wav","calls-001.wav"]}`} {
		f, err := z.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(f)
		f.Close()
		if err != nil || strings.TrimSpace(string(got)) != want {
			t.Fatal(name, string(got), err)
		}
	}
	if _, err := run(t, "test", "--pack", "../escape", "-o", "-"); err == nil {
		t.Fatal("accepted unsafe pack name")
	}
}

func TestPCM(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "silence.wav")
	dest := filepath.Join(dir, "sample.wav")
	if err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "anullsrc", "-t", "0.1", source).Run(); err != nil {
		t.Fatal(err)
	}
	a := audioOptions{hz: 44100, bits: 16, normalize: true}
	if err := a.encode(t.Context(), source, dest, "wav", nil); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("ffprobe", "-v", "error", "-show_entries", "stream=sample_rate,bits_per_sample,channels", "-of", "csv=p=0", dest).Output()
	if err != nil || strings.TrimSpace(string(out)) != "44100,1,16" {
		t.Fatalf("%s %v", out, err)
	}
	if err := a.export(t.Context(), engine{}, "", dest, "wav", nil); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("expected existing file error, got %v", err)
	}
	a.trim = true
	var buf bytes.Buffer
	if err := a.encode(t.Context(), source, "-", "aiff", &buf); err == nil || buf.Len() != 0 {
		t.Fatal("trimming silence should not publish an empty clip")
	}
	for _, args := range [][]string{{"--trim"}, {"-e", "nope", "-o", "file.wav"}, {"--bit-depth", "8", "-o", "file.wav"}, {"--sample-rate", "44100", "-o", "file.opus"}} {
		if _, err := run(t, "test", append(args, "--dry-run")...); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
}

func TestStationSound(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "speech.wav")
	if err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "anullsrc", "-t", "0.1", source).Run(); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	a := audioOptions{hz: 48000, bits: 16, effect: "station"}
	if err := a.encode(t.Context(), source, "-", "wav", &out); err != nil {
		t.Fatal(err)
	}
	// 0.1 s of silence, 0.4 s of padding and noise in all of it.
	if n := out.Len(); n < 45000 || n > 52000 || bytes.Count(out.Bytes(), []byte{0}) > n/2 {
		t.Fatalf("%d bytes, %d zeros", n, bytes.Count(out.Bytes(), []byte{0}))
	}
}
