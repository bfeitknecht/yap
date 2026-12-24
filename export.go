package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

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

func export(ctx context.Context, e engine, text, path, format string, stdout io.Writer) error {
	dir, err := os.MkdirTemp("", "yap-")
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
	return encode(ctx, source, path, format, stdout)
}

func encode(ctx context.Context, source, path, format string, stdout io.Writer) error {
	encoded := filepath.Join(filepath.Dir(source), "output."+format)
	args := []string{"-nostdin", "-v", "error", "-i", source, "-ar", "48000", "-ac", "1"}
	switch format {
	case "wav":
		args = append(args, "-c:a", "pcm_s24le")
	case "aiff":
		args = append(args, "-c:a", "pcm_s24be")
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
	f, err := os.Open(encoded)
	if err != nil {
		return err
	}
	defer f.Close()
	if path == "-" {
		_, err = io.Copy(stdout, f)
		return err
	}
	dest, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0666)
	if err != nil {
		return err
	}
	_, err = io.Copy(dest, f)
	closeErr := dest.Close()
	if err != nil {
		return err
	}
	return closeErr
}
