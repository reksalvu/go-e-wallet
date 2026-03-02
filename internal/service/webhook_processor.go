package service

import (
	"context"
	"go-e-wallet/internal/domain"
	"go-e-wallet/pkg/concurrent"
	"sync"

	"github.com/google/uuid"
)

type WebhookEvent struct {
	TransactionID uuid.UUID
	Status        domain.TransactionStatus
}

type WebhookProcessor struct {
	walletService WalletService
	pool          *concurrent.WorkerPool[WebhookEvent]
	mu            sync.RWMutex
	failedEvents  []WebhookEvent
}

func NewWebhookProcessor(walletService WalletService) *WebhookProcessor {
	processor := &WebhookProcessor{
		walletService: walletService,
		failedEvents:  make([]WebhookEvent, 0),
	}

	return processor
}

// Start initializes the worker pool for processing webhooks
func (wp *WebhookProcessor) Start(ctx context.Context, numWorkers int) {
	wp.pool = concurrent.NewWorkerPool(ctx, numWorkers, func(ctx context.Context, event WebhookEvent) error {
		err := wp.walletService.HandlePaymentWebhook(ctx, event.TransactionID, event.Status)
		if err != nil {
			// Track failed events for retry logic
			wp.mu.Lock()
			wp.failedEvents = append(wp.failedEvents, event)
			wp.mu.Unlock()
		}
		return err
	})
}

func (wp *WebhookProcessor) ProcessWebhook(event WebhookEvent) error {
	if wp.pool == nil {
		// Fallback to synchronous processing if pool is not initialized
		return wp.walletService.HandlePaymentWebhook(context.Background(), event.TransactionID, event.Status)
	}
	return wp.pool.Submit(event)
}

func (wp *WebhookProcessor) GetFailedEvents() []WebhookEvent {
	wp.mu.RLock()
	defer wp.mu.RUnlock()

	// Return a copy to avoid race conditions
	failed := make([]WebhookEvent, len(wp.failedEvents))
	copy(failed, wp.failedEvents)
	return failed
}

func (wp *WebhookProcessor) ClearFailedEvents() {
	wp.mu.Lock()
	defer wp.mu.Unlock()
	wp.failedEvents = make([]WebhookEvent, 0)
}

func (wp *WebhookProcessor) Close() {
	if wp.pool != nil {
		wp.pool.Close()
	}
}

func (wp *WebhookProcessor) Stop() {
	if wp.pool != nil {
		wp.pool.Stop()
	}
}
