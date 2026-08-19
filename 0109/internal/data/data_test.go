package data

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAutoReplies(t *testing.T) {
	rows, err := LoadAutoReplies(filepath.Join("..", "..", "data", "task3_auto_replies.json"))
	if err != nil {
		t.Fatalf("LoadAutoReplies() error = %v", err)
	}
	if len(rows) != 20 {
		t.Fatalf("len(rows) = %d, want 20", len(rows))
	}
	if rows[0].ID != "case_01" || rows[0].UserQuestion == "" || rows[0].AutoReply == "" {
		t.Fatalf("first row not loaded correctly: %+v", rows[0])
	}
}

func TestLoadAutoRepliesMissingField(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(path, []byte(`[{"id":"case_x","user_question":"hello"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := LoadAutoReplies(path)
	if err == nil {
		t.Fatal("LoadAutoReplies() error = nil, want missing field error")
	}
}
