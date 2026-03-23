package entities

import "time"

// User represents a SaaS account owner from a company.
type User struct {
	ID           string
	Name         string
	Email        string
	Company      string
	PasswordHash string
	CreatedAt    time.Time
}
