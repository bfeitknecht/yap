package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

type audioOptions struct {
	hz, bits        int
	trim, normalize bool
	effect          string
	pitch           int
}

var effects = map[string]string{
	"radio": "highpass=f=350,lowpass=f=3200,acompressor=threshold=0.08:ratio=5:makeup=2",
	"robot": "tremolo=f=42:d=0.8,flanger=delay=2:depth=1:width=60",
	"echo":  "aecho=0.8:0.75:110|220:0.4|0.2",
	"lofi":  "lowpass=f=3700,acrusher=bits=7:samples=4:mix=0.8",
}

func (a audioOptions) validate(format string) error {
	if a.effect != "" && effects[a.effect] == "" {
		return errors.New("effect must be radio, robot, echo or lofi")
	}
	if a.pitch < -12 || a.pitch > 12 {
		return errors.New("pitch must be -12 to 12 semitones")
	}
	if format == "" && (a.trim || a.normalize) {
		return errors.New("--trim and --normalize require -o")
	}
	if format != "wav" && format != "aiff" && (a.hz != 48000 || a.bits != 24) {
		return errors.New("custom sample rate and bit depth require WAV or AIFF output")
	}
	if a.bits != 16 && a.bits != 24 {
		return errors.New("bit depth must be 16 or 24")
	}
	if a.hz < 8000 || a.hz > 192000 {
		return errors.New("sample rate must be 8000–192000 Hz")
	}
	return nil
}

func outputFormat(path, format string) (string, error) {
	if path == "" {
		if format != "" {
			return "", errors.New("--format requires -o")
		}
		return "", nil
	}
	if format == "" {
		format = strings.TrimPrefix(filepath.Ext(path), ".")
		if path == "-" {
			format = "wav"
		}
	}
	switch strings.ToLower(format) {
	case "wav", "aiff", "mp3", "ogg", "opus", "flac":
		return strings.ToLower(format), nil
	case "aif":
		return "aiff", nil
	}
	return "", fmt.Errorf("unknown audio format %q; use --format", format)
}

func (a audioOptions) export(ctx context.Context, e engine, text, path, format string, stdout io.Writer) error {
	parent := ""
	if path != "-" && path != "" {
		absolute, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		parent = filepath.Dir(absolute)
		if _, err := os.Lstat(path); err == nil {
			return fmt.Errorf("%s already exists; choose a new filename", path)
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	dir, err := os.MkdirTemp(parent, ".yap-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	source := filepath.Join(dir, "speech.wav")
	if e.name == "say" {
		source = filepath.Join(dir, "speech.aiff")
	}
	if err := e.speak(ctx, text, source); err != nil {
		return err
	}
	return a.encode(ctx, source, path, format, stdout)
}

func (a audioOptions) encode(ctx context.Context, source, path, format string, stdout io.Writer) error {
	encoded := filepath.Join(filepath.Dir(source), "output."+format)
	args := []string{"-nostdin", "-v", "error", "-abort_on", "empty_output", "-i", source, "-ar", strconv.Itoa(a.hz), "-ac", "1"}
	var filters []string
	if a.trim {
		const edge = "silenceremove=start_periods=1:start_threshold=-50dB:start_silence=0.01"
		filters = append(filters, edge, "areverse", edge, "areverse")
	}
	if a.pitch != 0 {
		ratio := math.Exp2(float64(a.pitch) / 12)
		filters = append(filters, fmt.Sprintf("aresample=48000,asetrate=%d,aresample=48000,atempo=%.6f", int(math.Round(48000*ratio)), 1/ratio))
	}
	if a.effect != "" {
		filters = append(filters, effects[a.effect])
	}
	if a.normalize {
		filters = append(filters, "loudnorm=I=-16:TP=-1.5:LRA=11")
	}
	if len(filters) > 0 {
		args = append(args, "-af", strings.Join(filters, ","))
	}
	switch format {
	case "wav":
		args = append(args, "-c:a", fmt.Sprintf("pcm_s%dle", a.bits))
	case "aiff":
		args = append(args, "-c:a", fmt.Sprintf("pcm_s%dbe", a.bits))
	case "ogg":
		args = append(args, "-c:a", "libvorbis")
	case "opus":
		args = append(args, "-c:a", "libopus")
	}
	c := exec.CommandContext(ctx, "ffmpeg", append(args, encoded)...)
	c.Stderr = os.Stderr
	if err := c.Run(); err != nil {
		return fmt.Errorf("ffmpeg: %w", err)
	}
	if path == "" {
		player := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error", "-i", encoded, "-f", "alsa", "default")
		if runtime.GOOS == "darwin" {
			player = exec.CommandContext(ctx, "afplay", encoded)
		}
		player.Stderr = os.Stderr
		return player.Run()
	}
	return publish(encoded, path, stdout)
}

func publish(encoded, path string, stdout io.Writer) error {
	if path != "-" {
		return os.Link(encoded, path)
	}
	f, err := os.Open(encoded)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(stdout, f)
	return err
}
