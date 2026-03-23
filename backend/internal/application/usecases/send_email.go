package usecases

import (
	"context"

	"zynkro-backend/internal/application/services"
)

type SendEmailUseCase struct {
	emailSender services.EmailSender
}

func NewSendEmailUseCase(emailSender services.EmailSender) *SendEmailUseCase {
	return &SendEmailUseCase{emailSender: emailSender}
}

func (uc *SendEmailUseCase) Execute(ctx context.Context, to, subject, body string) error {
	return uc.emailSender.Send(ctx, to, subject, body)
}
