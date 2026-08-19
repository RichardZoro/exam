package kb

import (
	"encoding/json"
	"fmt"
	"os"
)

type Article struct {
	ID        string `json:"id"`
	Question  string `json:"question"`
	Answer    string `json:"answer"`
	Category  string `json:"category"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func LoadArticles(path string) ([]Article, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read articles: %w", err)
	}

	var articles []Article
	if err := json.Unmarshal(raw, &articles); err != nil {
		return nil, fmt.Errorf("parse articles json: %w", err)
	}
	if len(articles) == 0 {
		return nil, fmt.Errorf("no articles found in %s", path)
	}
	return articles, nil
}

func LoadContext(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read business context: %w", err)
	}
	if len(raw) == 0 {
		return "", fmt.Errorf("business context is empty: %s", path)
	}
	return string(raw), nil
}
