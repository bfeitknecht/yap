package main

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

//go:embed worker.py
var worker string

type request struct {
	Text, Target, Output, Model, Style string
	Speaker, Rate                      int
	Pack, Code                         string
	Station                            bool
}

func translate(ctx context.Context, target, text string) (string, error) {
	return infer(ctx, request{Text: text, Target: target})
}

func infer(ctx context.Context, r request) (string, error) {
	conn, err := connect(ctx)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	if err := json.NewEncoder(conn).Encode(r); err != nil {
		return "", err
	}
	var result struct{ Text, Error string }
	if err := json.NewDecoder(conn).Decode(&result); err != nil {
		return "", fmt.Errorf("model worker: %w", err)
	}
	if result.Error != "" {
		return "", errors.New(result.Error)
	}
	return result.Text, nil
}

// Pass a listening socket to Python so concurrent callers can queue during startup.
func connect(ctx context.Context) (net.Conn, error) {
	python := os.Getenv("YAP_PYTHON")
	if python == "" {
		return nil, errors.New("enter the Nix shell to use local models")
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(cache, "yap")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()) {
		return nil, fmt.Errorf("expected private cache directory: %s", dir)
	}
	version := sha256.Sum256([]byte(worker + python + os.Getenv("YAP_TRANSLATION") + os.Getenv("YAP_KOKORO")))
	path := filepath.Join(dir, fmt.Sprintf("%x.sock", version[:8]))
	lock, err := os.OpenFile(filepath.Join(dir, "start.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return nil, err
	}
	var dial net.Dialer
	conn, err := dial.DialContext(ctx, "unix", path)
	if !errors.Is(err, syscall.ECONNREFUSED) && !errors.Is(err, os.ErrNotExist) {
		return conn, err
	}
	if errors.Is(err, syscall.ECONNREFUSED) {
		if err := os.Remove(path); err != nil {
			return nil, err
		}
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return nil, err
	}
	defer listener.Close()
	file, err := listener.File()
	if err != nil {
		return nil, err
	}
	defer file.Close()
	cmd := exec.Command(python, "-I", "-c", worker)
	cmd.Dir = dir
	cmd.ExtraFiles = []*os.File{file}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	go cmd.Wait()
	listener.SetUnlinkOnClose(false)
	return dial.DialContext(ctx, "unix", path)
}
