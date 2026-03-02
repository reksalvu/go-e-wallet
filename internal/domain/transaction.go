package domain

import (
	"time"

	"github.com/google/uuid"
)

type Transaction struct {
	ID                    uuid.UUID
	WalletID              uuid.UUID
	TransactionGroupID    uuid.UUID
	Type                  TransactionType
	Direction             TransactionDirection
	Amount                float64
	Status                TransactionStatus
	ReferenceID           string
	ExternalBankName      string
	ExternalAccountNumber string
	Description           string
	CreatedAt             time.Time
	UpdatedAt             time.Time
	DeletedAt             time.Time
}

type TransactionPage struct {
	Data       []Transaction
	Page       int
	Limit      int
	Total      int
	TotalPages int
}

type TransactionType string
type TransactionDirection string
type TransactionStatus string

const (
	TransactionTypeTopup      TransactionType = "topup"
	TransactionTypeTransfer   TransactionType = "transfer"
	TransactionTypeWithdrawal TransactionType = "withdrawal"
)

const (
	TransactionDirectionCredit TransactionDirection = "credit"
	TransactionDirectionDebit  TransactionDirection = "debit"
)

const (
	TransactionStatusPending TransactionStatus = "pending"
	TransactionStatusSuccess TransactionStatus = "success"
	TransactionStatusFailed  TransactionStatus = "failed"
)

func (t TransactionType) IsValid() bool {
	switch t {
	case TransactionTypeTopup,
		TransactionTypeTransfer,
		TransactionTypeWithdrawal:
		return true
	}
	return false
}

func (t TransactionDirection) IsValid() bool {
	switch t {
	case TransactionDirectionCredit,
		TransactionDirectionDebit:
		return true
	}
	return false
}

func (t TransactionStatus) IsValid() bool {
	switch t {
	case TransactionStatusPending,
		TransactionStatusSuccess,
		TransactionStatusFailed:
		return true
	}
	return false
}
