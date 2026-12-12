package storage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"

	"github.com/goobermv/url-shortener-CLI/internal/models"
)

func LoadURLs() ([]models.URL, error) {
	data, err := os.ReadFile("data/urls.json")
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

	err = os.WriteFile("data/urls.json", data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write to file: %w", err)
	}

	return nil
}
