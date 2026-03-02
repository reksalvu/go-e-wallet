package repository

import (
	"context"
	"database/sql"
	"go-e-wallet/internal/domain"

	"github.com/google/uuid"
)

type WalletRepository interface {
	FindByID(ctx context.Context, tx *sql.Tx, walletID uuid.UUID) (*domain.Wallet, error)
	FindByUserID(ctx context.Context, tx *sql.Tx, userID uuid.UUID) (*domain.Wallet, error)
	UpdateBalance(ctx context.Context, tx *sql.Tx, walletID uuid.UUID, balance float64) error
}
