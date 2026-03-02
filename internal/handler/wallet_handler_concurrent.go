package handler

import (
	"go-e-wallet/internal/domain"
	"go-e-wallet/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type WalletHandlerConcurrent struct {
	WalletService    service.WalletService
	WebhookProcessor *service.WebhookProcessor
}

func NewWalletHandlerConcurrent(walletService service.WalletService, webhookProcessor *service.WebhookProcessor) *WalletHandlerConcurrent {
	return &WalletHandlerConcurrent{
		WalletService:    walletService,
		WebhookProcessor: webhookProcessor,
	}
}

// HandlePaymentWebhookAsync processes webhooks asynchronously via worker pool
func (h *WalletHandlerConcurrent) HandlePaymentWebhookAsync(ctx *gin.Context) {
	var req WalletHandlePaymentWebhookRequest

	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		WriteError(ctx, err)
		return
	}

	event := service.WebhookEvent{
		TransactionID: req.TransactionID,
		Status:        domain.TransactionStatus(req.Status),
	}

	err = h.WebhookProcessor.ProcessWebhook(event)
	if err != nil {
		WriteError(ctx, err)
		return
	}

	res := Response{
		Code:    http.StatusAccepted,
		Success: true,
		Message: "webhook received and queued for processing",
	}

	WriteResponseBody(ctx, res)
}
