package entities

import "time"

// Company models the business profile associated with users and leads.
type Company struct {
	ID        string
	Name      string
	CreatedAt time.Time
}
