package kb

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadArticles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "articles.json")
	raw := `[{"id":"KBX","question":"支持哪些支付方式？","answer":"支持微信支付。","category":"支付","created_at":"2024-01-01","updated_at":"2024-01-02"}]`
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}

	articles, err := LoadArticles(path)
	if err != nil {
		t.Fatalf("LoadArticles returned error: %v", err)
	}
	if len(articles) != 1 || articles[0].ID != "KBX" || articles[0].Category != "支付" {
		t.Fatalf("unexpected articles: %+v", articles)
	}
}

func TestLoadArticlesRejectsInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(path, []byte(`{bad`), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadArticles(path); err == nil {
		t.Fatal("expected invalid JSON error")
	}
}
