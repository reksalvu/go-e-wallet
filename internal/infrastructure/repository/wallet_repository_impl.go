package repository

import (
	"context"
	"database/sql"
	"errors"
	"go-e-wallet/internal/domain"
	"go-e-wallet/internal/repository"
	"time"

	"github.com/google/uuid"
)

type WalletRepositoryImpl struct {
}

func NewWalletRepository() repository.WalletRepository {
	return &WalletRepositoryImpl{}
}

func (r *WalletRepositoryImpl) FindByID(ctx context.Context, tx *sql.Tx, walletID uuid.UUID) (*domain.Wallet, error) {
	var wallet domain.Wallet

	stmt := "SELECT id, balance FROM wallets WHERE id = $1"
	err := tx.QueryRowContext(ctx, stmt, walletID).Scan(&wallet.ID, &wallet.Balance)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrWalletNotFound
		}

		return nil, err
	}

	return &wallet, nil
}

func (r *WalletRepositoryImpl) FindByUserID(ctx context.Context, tx *sql.Tx, userID uuid.UUID) (*domain.Wallet, error) {
	var wallet domain.Wallet

	stmt := "SELECT id, balance FROM wallets WHERE user_id = $1"
	err := tx.QueryRowContext(ctx, stmt, userID).Scan(&wallet.ID, &wallet.Balance)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrWalletNotFound
		}

		return nil, err
	}

	return &wallet, nil
}

func (r *WalletRepositoryImpl) UpdateBalance(ctx context.Context, tx *sql.Tx, walletID uuid.UUID, balance float64) error {
	stmt := "UPDATE wallets SET balance = $2, updated_at = $3 WHERE id = $1"
	_, err := tx.ExecContext(ctx, stmt, walletID, balance, time.Now())
	if err != nil {
		return err
	}
	return nil
}
