package data

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Reply struct {
	ID             string `json:"id"`
	UserQuestion   string `json:"user_question"`
	SystemReply    string `json:"system_reply"`
	KnowledgeBase  string `json:"knowledge_base"`
}

type GroundTruth struct {
	ID                string  `json:"id"`
	IsHallucination   bool    `json:"is_hallucination"`
	HallucinationType *string `json:"hallucination_type"`
	Detail            string  `json:"detail"`
}

func LoadReplies(path string) ([]Reply, error) {
	var items []Reply
	if err := loadJSON(path, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func LoadGroundTruth(path string) ([]GroundTruth, error) {
	var items []GroundTruth
	if err := loadJSON(path, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func loadJSON(path string, dst any) error {
	b, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := json.Unmarshal(b, dst); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	return nil
}

