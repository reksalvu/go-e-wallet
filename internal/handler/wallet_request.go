package handler

import "github.com/google/uuid"

type WalletCreateTopupRequest struct {
	Amount float64 `json:"amount" binding:"required"`
}

type WalletHandlePaymentWebhookRequest struct {
	TransactionID uuid.UUID `json:"transaction_id" binding:"required"`
	Status        string    `json:"status" binding:"required,oneof=pending success failed"`
}

type WalletTransferInternalRequest struct {
	ReceieverEmail string  `json:"receiver_email" binding:"required,email"`
	Amount         float64 `json:"amount" binding:"required"`
	Description    string  `json:"description"`
}

type WalletTransferExternalRequest struct {
	ExternalBankName      string  `json:"bank_name" binding:"required"`
	ExternalAccountNumber string  `json:"account_number" binding:"required"`
	Amount                float64 `json:"amount" binding:"required"`
	Description           string  `json:"description"`
}

type WalletGetTransactionRequest struct {
	Page  int `form:"page" binding:"required"`
	Limit int `form:"limit" binding:"required"`
}
