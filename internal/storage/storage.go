package storage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/goobermv/url-shortener-CLI/internal/models"
)

const (
	path = "data/urls.json"
)

func LoadURLs() ([]models.URL, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	if len(bytes.TrimSpace(data)) == 0 {
		return []models.URL{}, nil
	}

	var urlList []models.URL

	if err := json.Unmarshal(data, &urlList); err != nil {
		return nil, fmt.Errorf("faled to parse JSON from file: %w", err)
	}

	return urlList, nil
}

func SaveURLs(urls []models.URL) error {
	data, err := json.MarshalIndent(urls, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal into JSON: %w", err)
	}

	_, err = os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		file, err := os.Create(path)
		if err != nil {
			return fmt.Errorf("failed to create file: %w", err)
		}
		defer file.Close()
	} else if err != nil {
		return fmt.Errorf("error checking path: %w", err)
	}

	err = os.WriteFile(path, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write to file: %w", err)
	}

	return nil
}
