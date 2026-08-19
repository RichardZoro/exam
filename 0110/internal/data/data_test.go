package data

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRepliesAndTruth(t *testing.T) {
	dir := t.TempDir()
	repliesPath := filepath.Join(dir, "replies.json")
	truthPath := filepath.Join(dir, "truth.json")

	if err := os.WriteFile(repliesPath, []byte(`[{"id":"x1","user_question":"q","system_reply":"r","knowledge_base":"k"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(truthPath, []byte(`[{"id":"x1","is_hallucination":true,"hallucination_type":"参数编造","detail":"d"}]`), 0o644); err != nil {
		t.Fatal(err)
	}

	replies, err := LoadReplies(repliesPath)
	if err != nil || len(replies) != 1 || replies[0].ID != "x1" {
		t.Fatalf("unexpected replies: %#v err=%v", replies, err)
	}
	truths, err := LoadGroundTruth(truthPath)
	if err != nil || len(truths) != 1 || truths[0].HallucinationType == nil || *truths[0].HallucinationType != "参数编造" {
		t.Fatalf("unexpected truths: %#v err=%v", truths, err)
	}
}

