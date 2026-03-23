package repositories

import (
	"context"

	"zynkro-backend/internal/domain/entities"
)

type LeadRepository interface {
	Create(ctx context.Context, lead *entities.Lead) error
}
