package entities

import "time"

// Lead represents a potential customer captured from marketing or auth funnels.
type Lead struct {
	ID        string
	Name      string
	Email     string
	Company   string
	Source    string
	CreatedAt time.Time
}
