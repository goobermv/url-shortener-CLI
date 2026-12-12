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
