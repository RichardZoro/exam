package data

import (
	"encoding/json"
	"fmt"
	"os"
)

type AutoReply struct {
	ID           string `json:"id"`
	UserQuestion string `json:"user_question"`
	AutoReply    string `json:"auto_reply"`
}

type HumanRef struct {
	ID             string `json:"id"`
	HumanReference string `json:"human_reference"`
	AnnotatorNotes string `json:"annotator_notes"`
}

func LoadAutoReplies(path string) ([]AutoReply, error) {
	var rows []AutoReply
	if err := loadJSON(path, &rows); err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(rows))
	for i, row := range rows {
		if row.ID == "" {
			return nil, fmt.Errorf("auto replies row %d missing id", i)
		}
		if row.UserQuestion == "" {
			return nil, fmt.Errorf("auto replies %s missing user_question", row.ID)
		}
		if row.AutoReply == "" {
			return nil, fmt.Errorf("auto replies %s missing auto_reply", row.ID)
		}
		if _, ok := seen[row.ID]; ok {
			return nil, fmt.Errorf("duplicate auto reply id %s", row.ID)
		}
		seen[row.ID] = struct{}{}
	}
	return rows, nil
}

func LoadHumanRefs(path string) ([]HumanRef, error) {
	var rows []HumanRef
	if err := loadJSON(path, &rows); err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(rows))
	for i, row := range rows {
		if row.ID == "" {
			return nil, fmt.Errorf("human refs row %d missing id", i)
		}
		if row.HumanReference == "" {
			return nil, fmt.Errorf("human ref %s missing human_reference", row.ID)
		}
		if row.AnnotatorNotes == "" {
			return nil, fmt.Errorf("human ref %s missing annotator_notes", row.ID)
		}
		if _, ok := seen[row.ID]; ok {
			return nil, fmt.Errorf("duplicate human ref id %s", row.ID)
		}
		seen[row.ID] = struct{}{}
	}
	return rows, nil
}

func RefsByID(rows []HumanRef) map[string]HumanRef {
	out := make(map[string]HumanRef, len(rows))
	for _, row := range rows {
		out[row.ID] = row
	}
	return out
}

func loadJSON(path string, target any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := json.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}
