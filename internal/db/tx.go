package db

import (
	"context"
	"database/sql"
)

type TxManager interface {
	RunInTx(ctx context.Context, fn func(context.Context, *sql.Tx) error) error
}

type TxManagerImpl struct {
	DB *sql.DB
}

func NewTxManager(DB *sql.DB) TxManager {
	return &TxManagerImpl{
		DB: DB,
	}
}

func (m *TxManagerImpl) RunInTx(ctx context.Context, fn func(context.Context, *sql.Tx) error) error {
	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
		} else if err != nil {
			_ = tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()

	err = fn(ctx, tx)
	return err
}
