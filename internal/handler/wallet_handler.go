package handler

import (
	"go-e-wallet/internal/domain"
	"go-e-wallet/internal/service"
	pkg_jwt "go-e-wallet/pkg/jwt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type WalletHandler struct {
	WalletService service.WalletService
}

func NewWalletHandler(walletService service.WalletService) *WalletHandler {
	return &WalletHandler{
		WalletService: walletService,
	}
}

func (h *WalletHandler) GetBalance(ctx *gin.Context) {
	claims := ctx.MustGet("user").(*pkg_jwt.CustomClaims)

	wallet, err := h.WalletService.GetBalance(ctx, claims.UserID)
	if err != nil {
		WriteError(ctx, err)
		return
	}

	data := WalletGetBalanceResponse{
		Balance: wallet.Balance,
	}

	res := Response{
		Code:    http.StatusOK,
		Success: true,
		Message: "success get balance",
		Data:    data,
	}

	WriteResponseBody(ctx, res)
}

func (h *WalletHandler) GetTransactions(ctx *gin.Context) {
	var req WalletGetTransactionRequest

	err := ctx.ShouldBindQuery(&req)
	if err != nil {
		WriteError(ctx, err)
		return
	}

	claims := ctx.MustGet("user").(*pkg_jwt.CustomClaims)

	transactionPage, err := h.WalletService.GetTransactions(ctx, claims.UserID, req.Page, req.Limit)
	if err != nil {
		WriteError(ctx, err)
		return
	}

	transactionData := []WalletGetTransactionDataResponse{}

	for _, v := range transactionPage.Data {
		transaction := WalletGetTransactionDataResponse{
			ID:        v.ID,
			Type:      string(v.Type),
			Direction: string(v.Direction),
			Amount:    v.Amount,
			Status:    string(v.Status),
			CreatedAt: v.CreatedAt,
		}

		transactionData = append(transactionData, transaction)
	}

	data := WalletGetTransactionsResponse{
		Data:       transactionData,
		Page:       transactionPage.Page,
		Limit:      transactionPage.Limit,
		Total:      transactionPage.Total,
		TotalPages: transactionPage.TotalPages,
	}

	res := Response{
		Code:    http.StatusOK,
		Success: true,
		Message: "success get transactions",
		Data:    data,
	}

	WriteResponseBody(ctx, res)
}

// Get both balance and transactions concurrently
func (h *WalletHandler) GetDashboard(ctx *gin.Context) {
	var req WalletGetTransactionRequest

	err := ctx.ShouldBindQuery(&req)
	if err != nil {
		WriteError(ctx, err)
		return
	}

	claims := ctx.MustGet("user").(*pkg_jwt.CustomClaims)

	wallet, transactionPage, err := h.WalletService.GetBalanceAndTransactions(
		ctx,
		claims.UserID,
		req.Page,
		req.Limit,
	)
	if err != nil {
		WriteError(ctx, err)
		return
	}

	transactionData := []WalletGetTransactionDataResponse{}

	for _, v := range transactionPage.Data {
		transaction := WalletGetTransactionDataResponse{
			ID:        v.ID,
			Type:      string(v.Type),
			Direction: string(v.Direction),
			Amount:    v.Amount,
			Status:    string(v.Status),
			CreatedAt: v.CreatedAt,
		}

		transactionData = append(transactionData, transaction)
	}

	transactions := WalletGetTransactionsResponse{
		Data:       transactionData,
		Page:       transactionPage.Page,
		Limit:      transactionPage.Limit,
		Total:      transactionPage.Total,
		TotalPages: transactionPage.TotalPages,
	}

	data := WalletGetDashboardResponse{
		Balance:      wallet.Balance,
		Transactions: transactions,
	}

	res := Response{
		Code:    http.StatusOK,
		Success: true,
		Message: "success get dashboard",
		Data:    data,
	}

	WriteResponseBody(ctx, res)
}

func (h *WalletHandler) CreateTopup(ctx *gin.Context) {
	var req WalletCreateTopupRequest

	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		WriteError(ctx, err)
		return
	}

	claims := ctx.MustGet("user").(*pkg_jwt.CustomClaims)

	transaction, err := h.WalletService.CreateTopup(ctx, claims.UserID, req.Amount)
	if err != nil {
		WriteError(ctx, err)
		return
	}

	data := WalletCreateTopupResponse{
		TransactionID: transaction.ID,
		Status:        string(transaction.Status),
	}

	res := Response{
		Code:    http.StatusOK,
		Success: true,
		Message: "success create topup",
		Data:    data,
	}

	WriteResponseBody(ctx, res)
}

func (h *WalletHandler) HandlePaymentWebhook(ctx *gin.Context) {
	var req WalletHandlePaymentWebhookRequest

	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		WriteError(ctx, err)
		return
	}

	err = h.WalletService.HandlePaymentWebhook(ctx, req.TransactionID, domain.TransactionStatus(req.Status))
	if err != nil {
		WriteError(ctx, err)
		return
	}

	res := Response{
		Code:    http.StatusOK,
		Success: true,
		Message: "success (simulated callback)",
	}

	WriteResponseBody(ctx, res)
}

func (h *WalletHandler) TransferInternal(ctx *gin.Context) {
	var req WalletTransferInternalRequest

	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		WriteError(ctx, err)
		return
	}

	claims := ctx.MustGet("user").(*pkg_jwt.CustomClaims)

	input := service.WalletTransferInternalInput{
		SenderID:       claims.UserID,
		ReceieverEmail: req.ReceieverEmail,
		Amount:         req.Amount,
		Description:    req.Description,
	}

	transactionGroupID, err := h.WalletService.TransferInternal(ctx, input)
	if err != nil {
		WriteError(ctx, err)
		return
	}

	data := WalletTransferInternalResponse{
		TransactionGroupID: transactionGroupID,
		Status:             string(domain.TransactionStatusSuccess),
	}

	res := Response{
		Code:    http.StatusOK,
		Success: true,
		Message: "ok",
		Data:    data,
	}

	WriteResponseBody(ctx, res)
}

func (h *WalletHandler) TransferExternal(ctx *gin.Context) {
	var req WalletTransferExternalRequest

	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		WriteError(ctx, err)
		return
	}

	claims := ctx.MustGet("user").(*pkg_jwt.CustomClaims)

	input := service.WalletTransferExternalInput{
		UserID:                claims.UserID,
		ExternalBankName:      req.ExternalBankName,
		ExternalAccountNumber: req.ExternalAccountNumber,
		Amount:                req.Amount,
		Description:           req.Description,
	}

	transaction, err := h.WalletService.TransferExternal(ctx, input)
	if err != nil {
		WriteError(ctx, err)
		return
	}

	data := WalletTransferExternalResponse{
		TransactionID: transaction.ID,
		Status:        string(transaction.Status),
	}

	res := Response{
		Code:    http.StatusOK,
		Success: true,
		Message: "ok",
		Data:    data,
	}

	WriteResponseBody(ctx, res)
}
