package usecases

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"zynkro-backend/internal/domain/entities"
	"zynkro-backend/internal/domain/repositories"
	"zynkro-backend/internal/domain/valueobjects"
)

type CaptureLeadInput struct {
	Name    string
	Email   string
	Company string
	Source  string
}

type CaptureLeadUseCase struct {
	leadRepository repositories.LeadRepository
}

func NewCaptureLeadUseCase(leadRepository repositories.LeadRepository) *CaptureLeadUseCase {
	return &CaptureLeadUseCase{leadRepository: leadRepository}
}

func (uc *CaptureLeadUseCase) Execute(ctx context.Context, input CaptureLeadInput) error {
	if strings.TrimSpace(input.Name) == "" {
		return errors.New("name is required")
	}
	if strings.TrimSpace(input.Company) == "" {
		return errors.New("company is required")
	}
	if err := valueobjects.ValidateEmail(input.Email); err != nil {
		return err
	}

	lead := &entities.Lead{
		ID:        uuid.NewString(),
		Name:      strings.TrimSpace(input.Name),
		Email:     valueobjects.NormalizeEmail(input.Email),
		Company:   strings.TrimSpace(input.Company),
		Source:    strings.TrimSpace(input.Source),
		CreatedAt: time.Now().UTC(),
	}

	return uc.leadRepository.Create(ctx, lead)
}
