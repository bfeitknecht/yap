package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func translate(ctx context.Context, target, text string) (string, error) {
	endpoint := os.Getenv("YAP_TRANSLATE_URL")
	if endpoint == "" {
		endpoint = "http://127.0.0.1:5000/translate"
	}
	body, err := json.Marshal(map[string]string{"q": text, "source": "auto", "target": target, "format": "text"})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("start LibreTranslate or set YAP_TRANSLATE_URL: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("LibreTranslate: %s", res.Status)
	}
	var data struct {
		Text string `json:"translatedText"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(&data); err != nil {
		return "", fmt.Errorf("LibreTranslate: %w", err)
	}
	if strings.TrimSpace(data.Text) == "" {
		return "", errors.New("LibreTranslate returned no text")
	}
	return data.Text, nil
}
