package repositories
package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"zynkro-backend/internal/domain/entities"
)

type LeadRepositoryPG struct {
	pool *pgxpool.Pool
}

func NewLeadRepositoryPG(pool *pgxpool.Pool) *LeadRepositoryPG {
	return &LeadRepositoryPG{pool: pool}
}

func (r *LeadRepositoryPG) Create(ctx context.Context, lead *entities.Lead) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO leads (id, name, email, company, source, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		lead.ID, lead.Name, lead.Email, lead.Company, lead.Source, lead.CreatedAt,
	)
	return err
}
