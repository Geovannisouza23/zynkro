package email

import (
	"context"
	"log"
)

type ConsoleEmailSender struct{}

func NewConsoleEmailSender() *ConsoleEmailSender {
	return &ConsoleEmailSender{}
}

func (s *ConsoleEmailSender) Send(_ context.Context, to, subject, body string) error {
	log.Printf("EMAIL AUTOMATION\nTO: %s\nSUBJECT: %s\nBODY:\n%s\n", to, subject, body)
	return nil
}
