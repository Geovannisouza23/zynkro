package repositories
package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"zynkro-backend/internal/domain/entities"
)

type UserRepositoryPG struct {
	pool *pgxpool.Pool
}

func NewUserRepositoryPG(pool *pgxpool.Pool) *UserRepositoryPG {
	return &UserRepositoryPG{pool: pool}
}

func (r *UserRepositoryPG) Create(ctx context.Context, user *entities.User) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO users (id, name, email, company, password_hash, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		user.ID, user.Name, user.Email, user.Company, user.PasswordHash, user.CreatedAt,
	)
	return err
}

func (r *UserRepositoryPG) GetByEmail(ctx context.Context, email string) (*entities.User, error) {
	user := &entities.User{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, email, company, password_hash, created_at
		 FROM users WHERE email = $1`,
		email,
	).Scan(&user.ID, &user.Name, &user.Email, &user.Company, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return user, nil
}
