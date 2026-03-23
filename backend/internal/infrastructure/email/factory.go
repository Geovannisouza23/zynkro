package email

import "os"

func NewEmailSender() *ConsoleEmailSender {
	// Factory pattern entry point: can branch to SMTP/SES providers via env.
	provider := os.Getenv("EMAIL_PROVIDER")
	if provider == "" || provider == "console" {
		return NewConsoleEmailSender()
	}
	return NewConsoleEmailSender()
}
