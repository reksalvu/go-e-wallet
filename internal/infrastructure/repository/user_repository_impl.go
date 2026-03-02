package repository

import (
	"context"
	"database/sql"
	"errors"
	"go-e-wallet/internal/domain"
	"go-e-wallet/internal/infrastructure/database"
	"go-e-wallet/internal/repository"
	"time"

	"github.com/google/uuid"
)

type UserRepositoryImpl struct {
}

func NewUserRepository() repository.UserRepository {
	return &UserRepositoryImpl{}
}

func (r *UserRepositoryImpl) Save(ctx context.Context, tx *sql.Tx, user *domain.User) error {
	stmt := "INSERT INTO users (id, name, email, password, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)"
	_, err := tx.ExecContext(ctx, stmt, user.ID, user.Name, user.Email, user.Password, time.Now(), time.Now())
	if err != nil {
		if database.IsUniqueViolation(err) {
			return domain.ErrEmailAlreadyExists
		}

		return err
	}

	walletID := uuid.New()

	stmt = "INSERT INTO wallets (id, user_id, balance, created_at, updated_at) VALUES ($1, $2, $3, $4, $5)"
	_, err = tx.ExecContext(ctx, stmt, walletID, user.ID, 0, time.Now(), time.Now())
	if err != nil {
		return err
	}

	return nil
}

func (r *UserRepositoryImpl) FindByEmail(ctx context.Context, tx *sql.Tx, email string) (*domain.User, error) {
	var user domain.User

	stmt := "SELECT id, name, email, password, created_at, updated_at FROM users WHERE email = $1"
	err := tx.QueryRowContext(ctx, stmt, email).Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return &user, domain.ErrUserNotFound
		}

		return &user, err
	}

	return &user, nil
}

func (r *UserRepositoryImpl) FindByID(ctx context.Context, tx *sql.Tx, id uuid.UUID) (*domain.User, error) {
	var user domain.User

	stmt := "SELECT id, name, email FROM users where id = $1"
	err := tx.QueryRowContext(ctx, stmt, id).Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return &user, domain.ErrUserNotFound
		}

		return &user, err
	}

	return &user, err
}
