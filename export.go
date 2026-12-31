package main

import (
	"context"
	_ "embed"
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
	pitch           int
	effect          string
}

// Impulse responses that copy the sound of one real platform announcement.
var (
	//go:embed station/speaker.wav
	stationSpeaker []byte
	//go:embed station/noise.wav
	stationNoise []byte
)

// Compress the speech, play it through the small speaker, then add noise with the color of the recording.
const stationFilter = "aresample=24000,adelay=150,apad=pad_dur=0.25," +
	"compand=attacks=0.015:decays=0.015:points=-100/-84.1|-46.4/-30.5|0/-11.5[dry];" +
	"[dry][1:a]afir=irnorm=-1[speech];" +
	"anoisesrc=r=24000:a=0.0025:seed=1[white];[white][2:a]afir=irnorm=-1[noise];" +
	"[speech][noise]amix=normalize=0:duration=first,alimiter=limit=0.9:level=0"

func (a audioOptions) validate(format string) error {
	if a.pitch < -12 || a.pitch > 12 {
		return errors.New("pitch must be -12 to 12 semitones")
	}
	if a.effect != "" && a.effect != "station" {
		return fmt.Errorf("unknown effect %q; use station", a.effect)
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
	args := []string{"-nostdin", "-v", "error", "-abort_on", "empty_output", "-i", source}
	var filters []string
	if a.trim {
		const edge = "silenceremove=start_periods=1:start_threshold=-50dB:start_silence=0.01"
		filters = append(filters, edge, "areverse", edge, "areverse")
	}
	if a.pitch != 0 {
		ratio := math.Exp2(float64(a.pitch) / 12)
		filters = append(filters, fmt.Sprintf("aresample=48000,asetrate=%d,aresample=48000,atempo=%.6f", int(math.Round(48000*ratio)), 1/ratio))
	}
	if a.effect == "station" {
		for name, data := range map[string][]byte{"speaker.wav": stationSpeaker, "noise.wav": stationNoise} {
			if err := os.WriteFile(filepath.Join(filepath.Dir(source), name), data, 0o600); err != nil {
				return err
			}
		}
		args = append(args, "-i", filepath.Join(filepath.Dir(source), "speaker.wav"), "-i", filepath.Join(filepath.Dir(source), "noise.wav"))
		filters = append(filters, stationFilter)
	}
	if a.normalize {
		filters = append(filters, "loudnorm=I=-16:TP=-1.5:LRA=11")
	}
	if len(filters) > 0 {
		args = append(args, "-filter_complex", "[0:a]"+strings.Join(filters, ","))
	}
	args = append(args, "-ar", strconv.Itoa(a.hz), "-ac", "1")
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
