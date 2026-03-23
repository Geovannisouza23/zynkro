package usecases

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"zynkro-backend/internal/application/services"
	"zynkro-backend/internal/domain/entities"
	"zynkro-backend/internal/domain/repositories"
	"zynkro-backend/internal/domain/valueobjects"
)

type RegisterUserInput struct {
	Name     string
	Email    string
	Company  string
	Password string
}

type RegisterUserOutput struct {
	User  *entities.User
	Token string
}

type RegisterUserUseCase struct {
	userRepository  repositories.UserRepository
	passwordHasher  services.PasswordHasher
	tokenManager    services.TokenManager
	captureLeadUC   *CaptureLeadUseCase
	sendEmailUseCase *SendEmailUseCase
}

func NewRegisterUserUseCase(
	userRepository repositories.UserRepository,
	passwordHasher services.PasswordHasher,
	tokenManager services.TokenManager,
	captureLeadUC *CaptureLeadUseCase,
	sendEmailUseCase *SendEmailUseCase,
) *RegisterUserUseCase {
	return &RegisterUserUseCase{
		userRepository:  userRepository,
		passwordHasher:  passwordHasher,
		tokenManager:    tokenManager,
		captureLeadUC:   captureLeadUC,
		sendEmailUseCase: sendEmailUseCase,
	}
}

func (uc *RegisterUserUseCase) Execute(ctx context.Context, input RegisterUserInput) (*RegisterUserOutput, error) {
	if strings.TrimSpace(input.Name) == "" {
		return nil, errors.New("name is required")
	}
	if strings.TrimSpace(input.Company) == "" {
		return nil, errors.New("company is required")
	}
	if len(strings.TrimSpace(input.Password)) < 8 {
		return nil, errors.New("password must have at least 8 characters")
	}
	if err := valueobjects.ValidateEmail(input.Email); err != nil {
		return nil, err
	}

	normalizedEmail := valueobjects.NormalizeEmail(input.Email)
	existingUser, err := uc.userRepository.GetByEmail(ctx, normalizedEmail)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, errors.New("user already exists")
	}

	hash, err := uc.passwordHasher.Hash(strings.TrimSpace(input.Password))
	if err != nil {
		return nil, err
	}

	user := &entities.User{
		ID:           uuid.NewString(),
		Name:         strings.TrimSpace(input.Name),
		Email:        normalizedEmail,
		Company:      strings.TrimSpace(input.Company),
		PasswordHash: hash,
		CreatedAt:    time.Now().UTC(),
	}
	if err := uc.userRepository.Create(ctx, user); err != nil {
		return nil, err
	}

	if err := uc.captureLeadUC.Execute(ctx, CaptureLeadInput{
		Name:    user.Name,
		Email:   user.Email,
		Company: user.Company,
		Source:  "registration",
	}); err != nil {
		return nil, err
	}

	subject := "Let\u2019s automate your business \u2013 Free consultation"
	body := fmt.Sprintf(
		"Hi %s,\n\nThank you for registering with Zynkro Tech.\n\nWe help Irish SMEs replace spreadsheet-heavy, manual work with automated systems, integrations, and clear dashboards.\n\nBook your free consultation and we will map your highest-impact opportunities:\nhttps://zynkrotech.ie/book-consultation\n\nTalk soon,\nZynkro Tech",
		user.Name,
	)
	if err := uc.sendEmailUseCase.Execute(ctx, user.Email, subject, body); err != nil {
		return nil, err
	}

	token, err := uc.tokenManager.GenerateToken(user.ID, user.Email, user.Name, user.Company)
	if err != nil {
		return nil, err
	}

	return &RegisterUserOutput{User: user, Token: token}, nil
}
