package main

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func writePack(path, name string, stdout io.Writer, stdin io.Reader, source string, args []string, render func(string, io.Writer) error) error {
	if !regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{0,63}$`).MatchString(name) {
		return errors.New("use a pack name such as droids or radio_1")
	}
	parent := ""
	if path != "-" {
		parent = filepath.Dir(path)
		if _, err := os.Lstat(path); err == nil {
			return fmt.Errorf("%s already exists", path)
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	file, err := os.CreateTemp(parent, ".yap-*.zip")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	z := zip.NewWriter(file)
	var samples []string
	if len(args) > 0 {
		args = []string{strings.Join(args, "\n")}
	}
	err = input(stdin, source, args, true, func(text string) error {
		filename := fmt.Sprintf("%s-%03d.wav", name, len(samples))
		w, err := z.Create(filename)
		if err != nil {
			return err
		}
		if err := render(text, w); err != nil {
			return err
		}
		samples = append(samples, filename)
		return nil
	})
	if err != nil {
		return err
	}
	if len(samples) == 0 {
		return errors.New("provide at least one sample")
	}
	w, err := z.Create("strudel.json")
	if err != nil {
		return err
	}
	if err := json.NewEncoder(w).Encode(map[string][]string{name: samples}); err != nil {
		return err
	}
	if err := z.Close(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return publish(file.Name(), path, stdout)
}
