package data

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

const TimeLayout = "2006-01-02 15:04"

type Ticket struct {
	TicketID            string    `json:"ticket_id"`
	CreatedAt           time.Time `json:"-"`
	CreatedAtRaw        string    `json:"created_at"`
	Category            string    `json:"category"`
	Description         string    `json:"description"`
	Priority            string    `json:"priority"`
	ResolutionTimeHours float64   `json:"resolution_time_hours"`
	Satisfaction        float64   `json:"satisfaction"`
	Channel             string    `json:"channel"`
	IsResolved          bool      `json:"is_resolved"`
}

type ticketJSON struct {
	TicketID            string  `json:"ticket_id"`
	CreatedAt           string  `json:"created_at"`
	Category            string  `json:"category"`
	Description         string  `json:"description"`
	Priority            string  `json:"priority"`
	ResolutionTimeHours float64 `json:"resolution_time_hours"`
	Satisfaction        float64 `json:"satisfaction"`
	Channel             string  `json:"channel"`
	IsResolved          bool    `json:"is_resolved"`
}

func (t *Ticket) UnmarshalJSON(data []byte) error {
	var aux ticketJSON
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	createdAt, err := time.ParseInLocation(TimeLayout, aux.CreatedAt, time.Local)
	if err != nil {
		return fmt.Errorf("parse created_at for %s: %w", aux.TicketID, err)
	}
	*t = Ticket{
		TicketID:            aux.TicketID,
		CreatedAt:           createdAt,
		CreatedAtRaw:        aux.CreatedAt,
		Category:            aux.Category,
		Description:         aux.Description,
		Priority:            aux.Priority,
		ResolutionTimeHours: aux.ResolutionTimeHours,
		Satisfaction:        aux.Satisfaction,
		Channel:             aux.Channel,
		IsResolved:          aux.IsResolved,
	}
	return nil
}

func (t Ticket) Validate() error {
	var problems []string
	if strings.TrimSpace(t.TicketID) == "" {
		problems = append(problems, "ticket_id is required")
	}
	if t.CreatedAt.IsZero() {
		problems = append(problems, "created_at is required")
	}
	if strings.TrimSpace(t.Category) == "" {
		problems = append(problems, "category is required")
	}
	if strings.TrimSpace(t.Priority) == "" {
		problems = append(problems, "priority is required")
	}
	if strings.TrimSpace(t.Channel) == "" {
		problems = append(problems, "channel is required")
	}
	if t.ResolutionTimeHours < 0 {
		problems = append(problems, "resolution_time_hours must be non-negative")
	}
	if t.Satisfaction < 1 || t.Satisfaction > 5 {
		problems = append(problems, "satisfaction must be between 1 and 5")
	}
	if len(problems) > 0 {
		return fmt.Errorf("ticket %s invalid: %s", t.TicketID, strings.Join(problems, "; "))
	}
	return nil
}

func LoadTickets(path string) ([]Ticket, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var tickets []Ticket
	if err := json.Unmarshal(raw, &tickets); err != nil {
		return nil, err
	}
	for i := range tickets {
		if err := tickets[i].Validate(); err != nil {
			return nil, err
		}
	}
	return tickets, nil
}
