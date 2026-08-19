package data

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadTickets(t *testing.T) {
	tickets, err := LoadTickets(filepath.Join("..", "..", "data", "task5_tickets.json"))
	if err != nil {
		t.Fatalf("LoadTickets: %v", err)
	}
	if got := len(tickets); got != 50 {
		t.Fatalf("ticket count = %d, want 50", got)
	}
	if tickets[0].TicketID != "T001" {
		t.Fatalf("first ticket = %s", tickets[0].TicketID)
	}
	if tickets[0].CreatedAt.IsZero() {
		t.Fatalf("created_at not parsed")
	}
}

func TestLoadTicketsRejectsInvalidSatisfaction(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(path, []byte(`[{"ticket_id":"X1","created_at":"2024-06-01 10:00","category":"c","description":"d","priority":"高","resolution_time_hours":1,"satisfaction":9,"channel":"在线","is_resolved":true}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadTickets(path); err == nil {
		t.Fatal("expected validation error")
	}
}
