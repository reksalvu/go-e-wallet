package repository

import (
	"context"
	"database/sql"
	"go-e-wallet/internal/domain"

	"github.com/google/uuid"
)

type TransactionRepository interface {
	Create(ctx context.Context, tx *sql.Tx, transaction *domain.Transaction) error
	CreateBatch(ctx context.Context, tx *sql.Tx, transactions []*domain.Transaction) error
	FindByID(ctx context.Context, tx *sql.Tx, transactionID uuid.UUID) (*domain.Transaction, error)
	FindByWalletID(ctx context.Context, tx *sql.Tx, walletID uuid.UUID, page int, limit int) (*domain.TransactionPage, error)
	UpdateStatus(ctx context.Context, tx *sql.Tx, transactionID uuid.UUID, status domain.TransactionStatus) error
}
