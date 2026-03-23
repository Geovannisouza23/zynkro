package usecases

import (
	"context"
	"errors"
	"strings"

	"zynkro-backend/internal/application/services"
	"zynkro-backend/internal/domain/entities"
	"zynkro-backend/internal/domain/repositories"
	"zynkro-backend/internal/domain/valueobjects"
)

type LoginUserInput struct {
	Email    string
	Password string
}

type LoginUserOutput struct {
	User  *entities.User
	Token string
}

type LoginUserUseCase struct {
	userRepository repositories.UserRepository
	passwordHasher services.PasswordHasher
	tokenManager   services.TokenManager
}

func NewLoginUserUseCase(
	userRepository repositories.UserRepository,
	passwordHasher services.PasswordHasher,
	tokenManager services.TokenManager,
) *LoginUserUseCase {
	return &LoginUserUseCase{
		userRepository: userRepository,
		passwordHasher: passwordHasher,
		tokenManager:   tokenManager,
	}
}

func (uc *LoginUserUseCase) Execute(ctx context.Context, input LoginUserInput) (*LoginUserOutput, error) {
	if err := valueobjects.ValidateEmail(input.Email); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.Password) == "" {
		return nil, errors.New("password is required")
	}

	user, err := uc.userRepository.GetByEmail(ctx, valueobjects.NormalizeEmail(input.Email))
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("invalid credentials")
	}

	if err := uc.passwordHasher.Compare(user.PasswordHash, input.Password); err != nil {
		return nil, errors.New("invalid credentials")
	}

	token, err := uc.tokenManager.GenerateToken(user.ID, user.Email, user.Name, user.Company)
	if err != nil {
		return nil, err
	}

	return &LoginUserOutput{User: user, Token: token}, nil
}
