package repository

import (
	"context"
	"database/sql"
	"go-e-wallet/internal/domain"

	"github.com/google/uuid"
)

type UserRepository interface {
	Save(ctx context.Context, tx *sql.Tx, user *domain.User) error
	FindByEmail(ctx context.Context, tx *sql.Tx, email string) (*domain.User, error)
	FindByID(ctx context.Context, tx *sql.Tx, id uuid.UUID) (*domain.User, error)
}
