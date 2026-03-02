package handler

import (
	"time"

	"github.com/google/uuid"
)

type WalletGetBalanceResponse struct {
	Balance float64 `json:"balance"`
}

type WalletCreateTopupResponse struct {
	TransactionID uuid.UUID `json:"transaction_id"`
	Status        string    `json:"status"`
}

type WalletTransferInternalResponse struct {
	TransactionGroupID uuid.UUID `json:"transaction_group_id"`
	Status             string    `json:"status"`
}

type WalletTransferExternalResponse struct {
	TransactionID uuid.UUID `json:"transaction_id"`
	Status        string    `json:"status"`
}

type WalletGetTransactionsResponse struct {
	Data       []WalletGetTransactionDataResponse `json:"data"`
	Page       int                                `json:"page"`
	Limit      int                                `json:"limit"`
	Total      int                                `json:"total"`
	TotalPages int                                `json:"total_pages"`
}

type WalletGetTransactionDataResponse struct {
	ID        uuid.UUID `json:"id"`
	Type      string    `json:"type"`
	Direction string    `json:"direction"`
	Amount    float64   `json:"amount"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type WalletGetDashboardResponse struct {
	Balance      float64                       `json:"balance"`
	Transactions WalletGetTransactionsResponse `json:"transactions"`
}
