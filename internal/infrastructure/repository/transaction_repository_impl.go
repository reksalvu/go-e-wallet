package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"go-e-wallet/internal/domain"
	"go-e-wallet/internal/repository"
	"strings"
	"time"

	"github.com/google/uuid"
)

type TransactionRepositoryImpl struct {
}

// type Transaction struct {
// 	ID                    uuid.UUID
// 	WalletID              uuid.UUID
// 	TransactionGroupID    uuid.UUID
// 	Type                  TransactionType
// 	Direction             TransactionDirection
// 	Amount                string
// 	Status                TransactionStatus
// 	ReferenceID           string
// 	ExternalBankName      string
// 	ExternalAccountNumber string
// 	Description           string
// 	CreatedAt             time.Time
// 	UpdatedAt             time.Time
// 	DeletedAt             time.Time
// }

func NewTransactionRepository() repository.TransactionRepository {
	return &TransactionRepositoryImpl{}
}

func (r *TransactionRepositoryImpl) Create(ctx context.Context, tx *sql.Tx, transaction *domain.Transaction) error {
	stmt := `INSERT INTO transactions (
		id, 
		wallet_id,
		transaction_group_id,
		type,
		direction,
		amount,
		status,
		reference_id,
		external_bank_name,
		external_account_number,
		description,
		created_at,
		updated_at
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`
	_, err := tx.ExecContext(ctx, stmt,
		transaction.ID,
		transaction.WalletID,
		transaction.TransactionGroupID,
		transaction.Type,
		transaction.Direction,
		transaction.Amount,
		transaction.Status,
		transaction.ReferenceID,
		transaction.ExternalBankName,
		transaction.ExternalAccountNumber,
		transaction.Description,
		time.Now(),
		time.Now(),
	)
	if err != nil {
		return err
	}

	return nil
}

func (r *TransactionRepositoryImpl) CreateBatch(ctx context.Context, tx *sql.Tx, transactions []*domain.Transaction) error {
	placeholders := make([]string, len(transactions))
	args := make([]interface{}, 0, len(transactions)*4)

	for j, transaction := range transactions {
		placeholders[j] = fmt.Sprintf("($%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d)",
			len(args)+1, len(args)+2, len(args)+3, len(args)+4, len(args)+5, len(args)+6, len(args)+7, len(args)+8, len(args)+9, len(args)+10, len(args)+11, len(args)+12, len(args)+13,
		)
		args = append(args,
			transaction.ID,
			transaction.WalletID,
			transaction.TransactionGroupID,
			transaction.Type,
			transaction.Direction,
			transaction.Amount,
			transaction.Status,
			transaction.ReferenceID,
			transaction.ExternalBankName,
			transaction.ExternalAccountNumber,
			transaction.Description,
			time.Now(),
			time.Now(),
		)
	}

	stmt := fmt.Sprintf(`INSERT INTO transactions (
		id, 
		wallet_id,
		transaction_group_id,
		type,
		direction,
		amount,
		status,
		reference_id,
		external_bank_name,
		external_account_number,
		description,
		created_at,
		updated_at
	) VALUES %s`, strings.Join(placeholders, ","))
	_, err := tx.ExecContext(ctx, stmt, args...)
	if err != nil {
		return err
	}

	return nil
}

func (r *TransactionRepositoryImpl) FindByID(ctx context.Context, tx *sql.Tx, transactionID uuid.UUID) (*domain.Transaction, error) {
	var transaction domain.Transaction

	stmt := "SELECT id, wallet_id, amount, status FROM transactions WHERE id = $1"
	err := tx.QueryRowContext(ctx, stmt, transactionID).Scan(&transaction.ID, &transaction.WalletID, &transaction.Amount, &transaction.Status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrTransactionNotFound
		}
		return nil, err
	}

	return &transaction, nil
}

func (r *TransactionRepositoryImpl) FindByWalletID(ctx context.Context, tx *sql.Tx, walletID uuid.UUID, page int, limit int) (*domain.TransactionPage, error) {
	var transactions []domain.Transaction

	if page < 1 {
		page = 1
	}

	if limit < 1 && limit > 1000 {
		limit = 10
	}

	offset := (page - 1) * limit

	var total int
	stmt := "SELECT COUNT(*) FROM transactions WHERE wallet_id = $1"
	err := tx.QueryRowContext(ctx, stmt, walletID).Scan(&total)
	if err != nil {
		return nil, err
	}

	stmt = "SELECT id, type, direction, amount, status, created_at FROM transactions WHERE wallet_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3"
	rows, err := tx.QueryContext(ctx, stmt, walletID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var transaction domain.Transaction
		err := rows.Scan(&transaction.ID, &transaction.Type, &transaction.Direction, &transaction.Amount, &transaction.Status, &transaction.CreatedAt)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, transaction)
	}

	totalPages := (total + limit - 1) / limit

	transactionPage := domain.TransactionPage{
		Data:       transactions,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}

	return &transactionPage, nil
}

func (r *TransactionRepositoryImpl) UpdateStatus(ctx context.Context, tx *sql.Tx, transactionID uuid.UUID, status domain.TransactionStatus) error {
	stmt := "UPDATE transactions SET status = $2, updated_at = $3 WHERE id = $1"
	_, err := tx.ExecContext(ctx, stmt, transactionID, status, time.Now())
	if err != nil {
		return err
	}
	return nil
}
