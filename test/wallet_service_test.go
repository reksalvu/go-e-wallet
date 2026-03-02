package test

import (
	"context"
	"go-e-wallet/internal/domain"
	"go-e-wallet/internal/service"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// ============================================================================
// Service Layer Tests
// ============================================================================

// TestGetBalance_Success tests successful wallet balance retrieval
func TestGetBalance_Success(t *testing.T) {
	// Setup Mocks
	mockTxManager := new(MockTxManager)
	mockWalletRepository := new(MockWalletRepository)

	userID := uuid.New()
	expectedWallet := &domain.Wallet{
		ID:      uuid.New(),
		UserID:  userID,
		Balance: 100000,
	}

	mockTxManager.On("RunInTx", mock.Anything, mock.Anything).Return(nil)

	mockWalletRepository.On("FindByUserID", mock.Anything, mock.Anything, userID).Return(expectedWallet, nil)

	// Create service
	walletService := &service.WalletServiceImpl{
		TxManager:        mockTxManager,
		WalletRepository: mockWalletRepository,
	}

	// Call the method
	wallet, err := walletService.GetBalance(context.Background(), userID)

	// Assert results
	assert.NoError(t, err)
	assert.NotNil(t, wallet)
	assert.Equal(t, expectedWallet.ID, wallet.ID)
	assert.Equal(t, expectedWallet.Balance, wallet.Balance)

	// Verify mock
	mockTxManager.AssertExpectations(t)
	mockWalletRepository.AssertExpectations(t)
}

// TestGetBalance_WalletNotFound tests when wallet doesn't exist
func TestGetBalance_WalletNotFound(t *testing.T) {
	// Setup mocks
	mockTxManager := new(MockTxManager)
	mockWalletRepository := new(MockWalletRepository)

	userID := uuid.New()

	mockTxManager.On("RunInTx", mock.Anything, mock.Anything).Return(nil)

	mockWalletRepository.On("FindByUserID", mock.Anything, mock.Anything, userID).Return(nil, domain.ErrWalletNotFound)

	// Create service
	walletService := &service.WalletServiceImpl{
		TxManager:        mockTxManager,
		WalletRepository: mockWalletRepository,
	}

	// Call the method
	wallet, err := walletService.GetBalance(context.Background(), userID)

	// Assert results
	assert.Error(t, err)
	assert.Nil(t, wallet)
	assert.Equal(t, err, domain.ErrWalletNotFound)

	// Verify mock
	mockTxManager.AssertExpectations(t)
	mockWalletRepository.AssertExpectations(t)
}

// TestGetTransactions_Success
func TestGetTransactions_Success(t *testing.T) {
	// Setup mocks
	mockTxManager := new(MockTxManager)
	mockWalletRepository := new(MockWalletRepository)
	mockTransactionRepository := new(MockTransactionRepository)

	userID := uuid.New()

	walletExpected := &domain.Wallet{
		ID: uuid.New(),
	}

	transactionPageExpected := &domain.TransactionPage{
		Data:       []domain.Transaction{},
		Page:       1,
		Limit:      10,
		Total:      5,
		TotalPages: 1,
	}

	mockTxManager.On("RunInTx", mock.Anything, mock.Anything).Return(nil)

	mockWalletRepository.On("FindByUserID", mock.Anything, mock.Anything, userID).Return(walletExpected, nil)

	mockTransactionRepository.On("FindByWalletID", mock.Anything, mock.Anything, walletExpected.ID, 1, 10).
		Return(transactionPageExpected, nil)

	// Create service
	walletService := &service.WalletServiceImpl{
		TxManager:             mockTxManager,
		WalletRepository:      mockWalletRepository,
		TransactionRepository: mockTransactionRepository,
	}

	// Call the method
	wallet, err := walletService.GetTransactions(context.Background(), userID, 1, 10)

	// Assert results
	assert.NoError(t, err)
	assert.NotNil(t, wallet)
	assert.Equal(t, transactionPageExpected.Data, wallet.Data)
	assert.Equal(t, transactionPageExpected.Page, wallet.Page)
	assert.Equal(t, transactionPageExpected.Limit, wallet.Limit)
	assert.Equal(t, transactionPageExpected.Total, wallet.Total)
	assert.Equal(t, transactionPageExpected.TotalPages, wallet.TotalPages)

	// Verify mock
	mockTxManager.AssertExpectations(t)
	mockWalletRepository.AssertExpectations(t)
	mockTransactionRepository.AssertExpectations(t)
}

// TestHandlerPaymentWebhook_Success
func TestHandlerPaymentWebhook_Success(t *testing.T) {
	// Setup mocks
	mockTxManager := new(MockTxManager)
	mockWalletRepository := new(MockWalletRepository)
	mockTransactionRepository := new(MockTransactionRepository)

	walletExpected := &domain.Wallet{
		ID:      uuid.New(),
		Balance: 50000,
	}

	transactionExpected := &domain.Transaction{
		ID:       uuid.New(),
		WalletID: uuid.New(),
		Status:   domain.TransactionStatusPending,
		Amount:   10000,
	}

	balanceExpected := walletExpected.Balance + transactionExpected.Amount

	mockTxManager.On("RunInTx", mock.Anything, mock.Anything).Return(nil)

	mockWalletRepository.
		On("FindByID", mock.Anything, mock.Anything, transactionExpected.WalletID).
		Return(walletExpected, nil)

	mockWalletRepository.
		On("UpdateBalance", mock.Anything, mock.Anything, transactionExpected.WalletID, balanceExpected).
		Return(nil)

	mockTransactionRepository.
		On("FindByID", mock.Anything, mock.Anything, transactionExpected.ID).
		Return(transactionExpected, nil)

	mockTransactionRepository.
		On("UpdateStatus", mock.Anything, mock.Anything, transactionExpected.ID, domain.TransactionStatusSuccess).
		Return(nil)

	// Create service
	walletService := &service.WalletServiceImpl{
		TxManager:             mockTxManager,
		WalletRepository:      mockWalletRepository,
		TransactionRepository: mockTransactionRepository,
	}

	// Call the method
	err := walletService.HandlePaymentWebhook(context.Background(), transactionExpected.ID, domain.TransactionStatusSuccess)

	// Assert results
	assert.NoError(t, err)

	// Verify mock
	mockTxManager.AssertExpectations(t)
	mockWalletRepository.AssertExpectations(t)
	mockTransactionRepository.AssertExpectations(t)
}

// TestHandlerPaymentWebhook_SuccessFailed
func TestHandlerPaymentWebhook_SuccessFailed(t *testing.T) {
	// Setup mocks
	mockTxManager := new(MockTxManager)
	mockTransactionRepository := new(MockTransactionRepository)

	transactionExpected := &domain.Transaction{
		ID:       uuid.New(),
		WalletID: uuid.New(),
		Status:   domain.TransactionStatusPending,
		Amount:   10000,
	}

	mockTxManager.On("RunInTx", mock.Anything, mock.Anything).Return(nil)

	mockTransactionRepository.On("FindByID", mock.Anything, mock.Anything, transactionExpected.ID).Return(transactionExpected, nil)

	mockTransactionRepository.On("UpdateStatus", mock.Anything, mock.Anything, transactionExpected.ID, domain.TransactionStatusFailed).
		Return(nil)

	// Create service
	walletService := &service.WalletServiceImpl{
		TxManager:             mockTxManager,
		TransactionRepository: mockTransactionRepository,
	}

	// Call the method
	err := walletService.HandlePaymentWebhook(context.Background(), transactionExpected.ID, domain.TransactionStatusFailed)

	// Assert results
	assert.NoError(t, err)

	// Verify mock
	mockTxManager.AssertExpectations(t)
	mockTransactionRepository.AssertExpectations(t)
}

// TestHandlerPaymentWebhook_TransactionNotFound
func TestHandlerPaymentWebhook_TransactionNotFound(t *testing.T) {
	// Setup mocks
	mockTxManager := new(MockTxManager)
	mockTransactionRepository := new(MockTransactionRepository)

	transactionExpected := &domain.Transaction{
		ID: uuid.New(),
	}

	mockTxManager.On("RunInTx", mock.Anything, mock.Anything).Return(nil)

	mockTransactionRepository.On("FindByID", mock.Anything, mock.Anything, transactionExpected.ID).Return(nil, domain.ErrTransactionNotFound)

	// Create service
	walletService := &service.WalletServiceImpl{
		TxManager:             mockTxManager,
		TransactionRepository: mockTransactionRepository,
	}

	// Call the method
	err := walletService.HandlePaymentWebhook(context.Background(), transactionExpected.ID, domain.TransactionStatusSuccess)

	// Assert results
	assert.Error(t, err)
	assert.Equal(t, err, domain.ErrTransactionNotFound)

	// Verify mock
	mockTxManager.AssertExpectations(t)
	// mockWalletRepository.AssertExpectations(t)
	mockTransactionRepository.AssertExpectations(t)
}

// TestHandlerPaymentWebhook_TransactionAlreadyProcessed
func TestHandlerPaymentWebhook_TransactionAlreadyProcessed(t *testing.T) {
	// Setup mocks
	mockTxManager := new(MockTxManager)
	mockTransactionRepository := new(MockTransactionRepository)

	transactionExpected := &domain.Transaction{
		ID:       uuid.New(),
		WalletID: uuid.New(),
		Status:   domain.TransactionStatusSuccess,
		Amount:   10000,
	}

	mockTxManager.On("RunInTx", mock.Anything, mock.Anything).Return(nil)

	mockTransactionRepository.On("FindByID", mock.Anything, mock.Anything, transactionExpected.ID).Return(transactionExpected, nil)

	// Create service
	walletService := &service.WalletServiceImpl{
		TxManager:             mockTxManager,
		TransactionRepository: mockTransactionRepository,
	}

	// Call the method
	err := walletService.HandlePaymentWebhook(context.Background(), transactionExpected.ID, domain.TransactionStatusSuccess)

	// Assert results
	assert.Error(t, err)
	assert.Equal(t, err, service.ErrTransactionAlreadyProcessed)

	// Verify mock
	mockTxManager.AssertExpectations(t)
	mockTransactionRepository.AssertExpectations(t)
}

// TestCreateTopup_Success tests successful topup transaction creation
func TestCreateTopup_Success(t *testing.T) {
	// Setup mocks
	mockTxManager := new(MockTxManager)
	mockTransactionRepository := new(MockTransactionRepository)
	mockWalletRepository := new(MockWalletRepository)

	userID := uuid.New()

	walletExpected := &domain.Wallet{
		ID: uuid.New(),
	}

	transactionExpected := &domain.Transaction{
		Type:      domain.TransactionTypeTopup,
		Direction: domain.TransactionDirectionCredit,
		Status:    domain.TransactionStatusPending,
	}

	amount := 10000.0

	mockTxManager.On("RunInTx", mock.Anything, mock.Anything).Return(nil)

	mockWalletRepository.On("FindByUserID", mock.Anything, mock.Anything, userID).Return(walletExpected, nil)

	mockTransactionRepository.On("Create", mock.Anything, mock.Anything, mock.MatchedBy(func(tn *domain.Transaction) bool {
		return tn.Type == transactionExpected.Type &&
			tn.Direction == transactionExpected.Direction &&
			tn.Status == transactionExpected.Status
	})).Return(nil)

	// Create service
	walletService := &service.WalletServiceImpl{
		TxManager:             mockTxManager,
		TransactionRepository: mockTransactionRepository,
		WalletRepository:      mockWalletRepository,
	}

	// Call the method
	transaction, err := walletService.CreateTopup(context.Background(), userID, amount)

	// Assert results
	assert.NoError(t, err)
	assert.NotNil(t, transaction)
	assert.Equal(t, amount, transaction.Amount)

	// Verify mock
	mockTxManager.AssertExpectations(t)
	mockTransactionRepository.AssertExpectations(t)
	mockWalletRepository.AssertExpectations(t)
}

// TestTransferInternal_Success tests successful internal transfer
func TestTransferInternal_Success(t *testing.T) {
	// Setup mocks
	mockTxManager := new(MockTxManager)
	mockTransactionRepository := new(MockTransactionRepository)
	mockWalletRepository := new(MockWalletRepository)
	mockUserRepository := new(MockUserRepository)

	senderID := uuid.New()
	receieverID := uuid.New()
	receiverEmail := "test@example.com"

	walletSenderExpected := &domain.Wallet{
		ID:      uuid.New(),
		Balance: 60000,
	}

	walletReceiverExpected := &domain.Wallet{
		ID:      uuid.New(),
		Balance: 10000,
	}

	receieverExpected := &domain.User{
		ID: receieverID,
	}

	amount := 10000.0
	balanceDeductSender := walletSenderExpected.Balance - amount
	balanceAddReceiver := walletReceiverExpected.Balance + amount

	mockTxManager.On("RunInTx", mock.Anything, mock.Anything).Return(nil)

	mockWalletRepository.On("FindByUserID", mock.Anything, mock.Anything, senderID).Return(walletSenderExpected, nil)
	mockUserRepository.On("FindByEmail", mock.Anything, mock.Anything, receiverEmail).Return(receieverExpected, nil)
	mockWalletRepository.On("FindByUserID", mock.Anything, mock.Anything, receieverID).Return(walletReceiverExpected, nil)
	mockTransactionRepository.On("CreateBatch", mock.Anything, mock.Anything, mock.MatchedBy(func(tn []*domain.Transaction) bool {
		return len(tn) == 2
	})).Return(nil)
	mockWalletRepository.On("UpdateBalance", mock.Anything, mock.Anything, walletSenderExpected.ID, balanceDeductSender).Return(nil)
	mockWalletRepository.On("UpdateBalance", mock.Anything, mock.Anything, walletReceiverExpected.ID, balanceAddReceiver).Return(nil)

	// Create service
	walletService := &service.WalletServiceImpl{
		TxManager:             mockTxManager,
		TransactionRepository: mockTransactionRepository,
		WalletRepository:      mockWalletRepository,
		UserRepository:        mockUserRepository,
	}

	input := service.WalletTransferInternalInput{
		SenderID:       senderID,
		ReceieverEmail: receiverEmail,
		Amount:         amount,
		Description:    "bayar makan",
	}

	// Call the method
	transactionGroupID, err := walletService.TransferInternal(context.Background(), input)

	// Assert results
	assert.NoError(t, err)
	assert.NotNil(t, transactionGroupID)

	// Verify mock
	mockTxManager.AssertExpectations(t)
	mockTransactionRepository.AssertExpectations(t)
	mockWalletRepository.AssertExpectations(t)
	mockUserRepository.AssertExpectations(t)
}

// TestTransferInternal_InsufficientBalance tests transfer with insufficient balance
func TestTransferInternal_InsufficientBalance(t *testing.T) {
	// Setup mocks
	mockTxManager := new(MockTxManager)
	mockWalletRepository := new(MockWalletRepository)

	senderID := uuid.New()
	receiverEmail := "test@example.com"

	walletSenderExpected := &domain.Wallet{
		ID:      uuid.New(),
		Balance: 30000,
	}
	amount := 50000.0

	mockTxManager.On("RunInTx", mock.Anything, mock.Anything).Return(nil)

	mockWalletRepository.On("FindByUserID", mock.Anything, mock.Anything, senderID).Return(walletSenderExpected, nil)

	// Create service
	walletService := &service.WalletServiceImpl{
		TxManager:        mockTxManager,
		WalletRepository: mockWalletRepository,
	}

	input := service.WalletTransferInternalInput{
		SenderID:       senderID,
		ReceieverEmail: receiverEmail,
		Amount:         amount,
		Description:    "bayar makan",
	}

	// Call the method
	transactionGroupID, err := walletService.TransferInternal(context.Background(), input)

	// Assert results
	assert.Error(t, err)
	assert.Equal(t, uuid.Nil, transactionGroupID)
	assert.Equal(t, err, service.ErrInsufficientBalance)

	// Verify mock
	mockTxManager.AssertExpectations(t)
	mockWalletRepository.AssertExpectations(t)
}

// TestTransferInternal_ReceiverEmailNotFound tests transfer wrong receiver email
func TestTransferInternal_ReceiverEmailNotFound(t *testing.T) {
	// Setup mocks
	mockTxManager := new(MockTxManager)
	mockWalletRepository := new(MockWalletRepository)
	mockUserRepository := new(MockUserRepository)

	senderID := uuid.New()
	receiverEmail := "test@example.com"

	walletSenderExpected := &domain.Wallet{
		ID:      uuid.New(),
		Balance: 60000,
	}

	amount := 10000.0

	mockTxManager.On("RunInTx", mock.Anything, mock.Anything).Return(nil)

	mockWalletRepository.On("FindByUserID", mock.Anything, mock.Anything, senderID).Return(walletSenderExpected, nil)
	mockUserRepository.On("FindByEmail", mock.Anything, mock.Anything, receiverEmail).Return(nil, domain.ErrUserNotFound)

	// Create service
	walletService := &service.WalletServiceImpl{
		TxManager:        mockTxManager,
		WalletRepository: mockWalletRepository,
		UserRepository:   mockUserRepository,
	}

	input := service.WalletTransferInternalInput{
		SenderID:       senderID,
		ReceieverEmail: receiverEmail,
		Amount:         amount,
		Description:    "bayar makan",
	}

	// Call the method
	transactionGroupID, err := walletService.TransferInternal(context.Background(), input)

	// Assert results
	assert.Error(t, err)
	assert.Equal(t, uuid.Nil, transactionGroupID)
	assert.Equal(t, err, service.ErrReceiverEmailNotFound)

	// Verify mock
	mockTxManager.AssertExpectations(t)
	mockWalletRepository.AssertExpectations(t)
	mockUserRepository.AssertExpectations(t)
}

// TestTransferInternal_TransferSelf tests transfer with self email
func TestTransferInternal_TransferSelf(t *testing.T) {
	// Setup mocks
	mockTxManager := new(MockTxManager)
	mockWalletRepository := new(MockWalletRepository)
	mockUserRepository := new(MockUserRepository)

	senderID := uuid.New()
	receiverEmail := "test@example.com"

	walletSenderExpected := &domain.Wallet{
		ID:      uuid.New(),
		Balance: 60000,
	}

	receieverExpected := &domain.User{
		ID: senderID,
	}

	amount := 10000.0

	mockTxManager.On("RunInTx", mock.Anything, mock.Anything).Return(nil)

	mockWalletRepository.On("FindByUserID", mock.Anything, mock.Anything, senderID).Return(walletSenderExpected, nil)
	mockUserRepository.On("FindByEmail", mock.Anything, mock.Anything, receiverEmail).Return(receieverExpected, nil)

	// Create service
	walletService := &service.WalletServiceImpl{
		TxManager:        mockTxManager,
		WalletRepository: mockWalletRepository,
		UserRepository:   mockUserRepository,
	}

	input := service.WalletTransferInternalInput{
		SenderID:       senderID,
		ReceieverEmail: receiverEmail,
		Amount:         amount,
		Description:    "bayar makan",
	}

	// Call the method
	transactionGroupID, err := walletService.TransferInternal(context.Background(), input)

	// Assert results
	assert.Error(t, err)
	assert.Equal(t, uuid.Nil, transactionGroupID)
	assert.Equal(t, err, service.ErrTransferSelf)

	// Verify mock
	mockTxManager.AssertExpectations(t)
	mockWalletRepository.AssertExpectations(t)
	mockUserRepository.AssertExpectations(t)
}

// TestTransferExternal_Success tests successful external transfer
func TestTransferExternal_Success(t *testing.T) {
	// Setup mocks
	mockTxManager := new(MockTxManager)
	mockTransactionRepository := new(MockTransactionRepository)
	mockWalletRepository := new(MockWalletRepository)

	userID := uuid.New()
	amount := 10000.0

	walletExpected := &domain.Wallet{
		ID:      uuid.New(),
		Balance: 60000,
	}

	transactionExpected := &domain.Transaction{
		ID:        uuid.New(),
		WalletID:  walletExpected.ID,
		Type:      domain.TransactionTypeWithdrawal,
		Direction: domain.TransactionDirectionDebit,
		Status:    domain.TransactionStatusPending,
		Amount:    amount,
	}

	// balanceDeduct := walletExpected.Balance - amount

	mockTxManager.On("RunInTx", mock.Anything, mock.Anything).Return(nil)

	mockWalletRepository.On("FindByUserID", mock.Anything, mock.Anything, userID).Return(walletExpected, nil)
	mockTransactionRepository.On("Create", mock.Anything, mock.Anything, mock.MatchedBy(func(tn *domain.Transaction) bool {
		tn.ID = transactionExpected.ID
		return tn.WalletID == transactionExpected.WalletID &&
			tn.Type == transactionExpected.Type &&
			tn.Direction == transactionExpected.Direction &&
			tn.Status == transactionExpected.Status &&
			tn.Amount == transactionExpected.Amount
	})).Return(nil)
	// mockTransactionRepository.On("UpdateStatus", mock.Anything, mock.Anything, transactionExpected.ID, domain.TransactionStatusSuccess).Return(nil)
	// mockWalletRepository.On("UpdateBalance", mock.Anything, mock.Anything, walletExpected.ID, balanceDeduct).Return(nil)

	// Create service
	walletService := &service.WalletServiceImpl{
		TxManager:             mockTxManager,
		TransactionRepository: mockTransactionRepository,
		WalletRepository:      mockWalletRepository,
	}

	input := service.WalletTransferExternalInput{
		UserID:                userID,
		ExternalBankName:      "BCA",
		ExternalAccountNumber: "1234567890",
		Amount:                amount,
		Description:           "ambil uang",
	}

	// Call the method
	transaction, err := walletService.TransferExternal(context.Background(), input)

	// Assert results
	assert.NoError(t, err)
	assert.NotNil(t, transaction)

	// Verify mock
	mockTxManager.AssertExpectations(t)
	mockTransactionRepository.AssertExpectations(t)
	mockWalletRepository.AssertExpectations(t)
}

// TestTransferExternal_InsufficientBalance tests transfer with insufficient balance
func TestTransferExternal_InsufficientBalance(t *testing.T) {
	// Setup mocks
	mockTxManager := new(MockTxManager)
	mockTransactionRepository := new(MockTransactionRepository)
	mockWalletRepository := new(MockWalletRepository)

	userID := uuid.New()
	amount := 100000.0

	walletExpected := &domain.Wallet{
		ID:      uuid.New(),
		Balance: 60000,
	}

	mockTxManager.On("RunInTx", mock.Anything, mock.Anything).Return(nil)

	mockWalletRepository.On("FindByUserID", mock.Anything, mock.Anything, userID).Return(walletExpected, nil)

	// Create service
	walletService := &service.WalletServiceImpl{
		TxManager:             mockTxManager,
		TransactionRepository: mockTransactionRepository,
		WalletRepository:      mockWalletRepository,
	}

	input := service.WalletTransferExternalInput{
		UserID:                userID,
		ExternalBankName:      "BCA",
		ExternalAccountNumber: "1234567890",
		Amount:                amount,
		Description:           "ambil uang",
	}

	// Call the method
	transaction, err := walletService.TransferExternal(context.Background(), input)

	// Assert results
	assert.Error(t, err)
	assert.Nil(t, transaction)
	assert.Equal(t, err, service.ErrInsufficientBalance)

	// Verify mock
	mockTxManager.AssertExpectations(t)
	mockTransactionRepository.AssertExpectations(t)
	mockWalletRepository.AssertExpectations(t)
}
