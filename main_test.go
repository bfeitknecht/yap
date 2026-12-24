package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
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
	for _, args := range [][]string{{"-f", file, "b"}, {"-r", "0", "b"}, {"-v", "hawking", "a"}, {"-l", "!!", "a"}, {"-o", "out.bad", "a"}, {"-f", "-"}} {
		out, err := run(t, "", append([]string{"--dry-run"}, args...)...)
		if err == nil || out != "" {
			t.Fatalf("%v: %q, %v", args, out, err)
		}
	}
}

func TestTranslation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["q"] != "hello" || body["target"] != "de" || body["source"] != "auto" {
			t.Errorf("unexpected request: %v", body)
		}
		w.Write([]byte(`{"translatedText":"Hallo"}`))
	}))
	defer server.Close()
	t.Setenv("YAP_TRANSLATE_URL", server.URL)
	out, err := run(t, "", "--language", "de", "--dry-run", "hello")
	if err != nil || out != "Hallo\n" {
		t.Fatalf("%q, %v", out, err)
	}
}

func TestPresetVoices(t *testing.T) {
	for _, p := range presets {
		e, _, err := resolve(t.Context(), p.name, "", 0)
		if err != nil {
			t.Fatal(err)
		}
		e.args = append(e.args, "-q")
		if err := e.speak(t.Context(), "hello", ""); err != nil {
			t.Errorf("%s: %v", p.name, err)
		}
	}
}

func TestVariants(t *testing.T) {
	out, err := run(t, "", "voices", "--all")
	if err != nil || !strings.Contains(out, "espeak:UniRobot\n") {
		t.Fatalf("%q, %v", out, err)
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
		a := audioOptions{hz: 48000, bits: 24, effect: map[string]string{"wav": "robot", "flac": "lofi", "ogg": "radio", "aiff": "echo"}[format], pitch: 3}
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
	err := writePack("-", "droid", &out, strings.NewReader("first\n\nsecond\n"), "", nil, func(text string, w io.Writer) error { _, err := io.WriteString(w, text); return err })
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(out.Bytes()), int64(out.Len()))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"droid-000.wav": "first", "droid-001.wav": "second", "strudel.json": `{"droid":["droid-000.wav","droid-001.wav"]}`} {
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
	for _, args := range [][]string{{"--trim"}, {"--bit-depth", "8", "-o", "file.wav"}, {"--sample-rate", "44100", "-o", "file.opus"}} {
		if _, err := run(t, "test", append(args, "--dry-run")...); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
}
