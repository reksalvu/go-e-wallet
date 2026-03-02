package service

import (
	"context"
	"database/sql"
	"go-e-wallet/internal/db"
	"go-e-wallet/internal/domain"
	"go-e-wallet/internal/repository"
	"go-e-wallet/pkg/concurrent"

	"github.com/google/uuid"
)

type WalletService interface {
	GetBalance(ctx context.Context, userID uuid.UUID) (*domain.Wallet, error)
	GetTransactions(ctx context.Context, userID uuid.UUID, page int, limit int) (*domain.TransactionPage, error)
	GetBalanceAndTransactions(ctx context.Context, userID uuid.UUID, page int, limit int) (*domain.Wallet, *domain.TransactionPage, error)
	CreateTopup(ctx context.Context, userID uuid.UUID, amount float64) (*domain.Transaction, error)
	HandlePaymentWebhook(ctx context.Context, transactionID uuid.UUID, status domain.TransactionStatus) error
	TransferInternal(ctx context.Context, input WalletTransferInternalInput) (uuid.UUID, error)
	TransferExternal(ctx context.Context, input WalletTransferExternalInput) (*domain.Transaction, error)
}

type WalletServiceImpl struct {
	TxManager             db.TxManager
	WalletRepository      repository.WalletRepository
	TransactionRepository repository.TransactionRepository
	UserRepository        repository.UserRepository
}

func NewWalletService(txManager db.TxManager, walletRepository repository.WalletRepository, transactionRepository repository.TransactionRepository, userRepository repository.UserRepository) WalletService {
	return &WalletServiceImpl{
		TxManager:             txManager,
		WalletRepository:      walletRepository,
		TransactionRepository: transactionRepository,
		UserRepository:        userRepository,
	}
}

func (s *WalletServiceImpl) GetBalance(ctx context.Context, userID uuid.UUID) (*domain.Wallet, error) {
	var wallet *domain.Wallet

	err := s.TxManager.RunInTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		walletResult, err := s.WalletRepository.FindByUserID(ctx, tx, userID)
		if err != nil {
			return err
		}

		wallet = walletResult

		return nil
	})

	if err != nil {
		return nil, err
	}

	return wallet, nil
}

func (s *WalletServiceImpl) GetTransactions(ctx context.Context, userID uuid.UUID, page int, limit int) (*domain.TransactionPage, error) {
	var transactionPage *domain.TransactionPage

	err := s.TxManager.RunInTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		wallet, err := s.WalletRepository.FindByUserID(ctx, tx, userID)
		if err != nil {
			return err
		}

		transactionPageResult, err := s.TransactionRepository.FindByWalletID(ctx, tx, wallet.ID, page, limit)
		if err != nil {
			return err
		}

		transactionPage = transactionPageResult

		return nil
	})

	if err != nil {
		return nil, err
	}

	return transactionPage, nil
}

func (s *WalletServiceImpl) GetBalanceAndTransactions(ctx context.Context, userID uuid.UUID, page int, limit int) (*domain.Wallet, *domain.TransactionPage, error) {
	balanceResult, transactionsResult := concurrent.Parallel2(
		ctx,
		func(ctx context.Context) (*domain.Wallet, error) {
			return s.GetBalance(ctx, userID)
		},
		func(ctx context.Context) (*domain.TransactionPage, error) {
			return s.GetTransactions(ctx, userID, page, limit)
		},
	)

	if balanceResult.Err != nil {
		return nil, nil, balanceResult.Err
	}

	if transactionsResult.Err != nil {
		return nil, nil, transactionsResult.Err
	}

	return balanceResult.Value, transactionsResult.Value, nil
}

func (s *WalletServiceImpl) CreateTopup(ctx context.Context, userID uuid.UUID, amount float64) (*domain.Transaction, error) {
	transaction := &domain.Transaction{
		ID:                 uuid.New(),
		TransactionGroupID: uuid.New(),
		Type:               domain.TransactionTypeTopup,
		Direction:          domain.TransactionDirectionCredit,
		Amount:             amount,
		Status:             domain.TransactionStatusPending,
	}

	err := s.TxManager.RunInTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		wallet, err := s.WalletRepository.FindByUserID(ctx, tx, userID)
		if err != nil {
			return err
		}

		transaction.WalletID = wallet.ID

		err = s.TransactionRepository.Create(ctx, tx, transaction)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return transaction, nil
}

func (s *WalletServiceImpl) HandlePaymentWebhook(ctx context.Context, transactionID uuid.UUID, status domain.TransactionStatus) error {
	err := s.TxManager.RunInTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		transaction, err := s.TransactionRepository.FindByID(ctx, tx, transactionID)
		if err != nil {
			return err
		}

		if transaction.Status != domain.TransactionStatusPending {
			return ErrTransactionAlreadyProcessed
		}

		err = s.TransactionRepository.UpdateStatus(ctx, tx, transactionID, status)
		if err != nil {
			return err
		}

		if status == domain.TransactionStatusSuccess {
			wallet, err := s.WalletRepository.FindByID(ctx, tx, transaction.WalletID)
			if err != nil {
				return err
			}

			balance := wallet.Balance + transaction.Amount

			err = s.WalletRepository.UpdateBalance(ctx, tx, transaction.WalletID, balance)
			if err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return err
	}

	return nil
}

type WalletTransferInternalInput struct {
	SenderID       uuid.UUID
	ReceieverEmail string
	Amount         float64
	Description    string
}

func (s *WalletServiceImpl) TransferInternal(ctx context.Context, input WalletTransferInternalInput) (uuid.UUID, error) {
	var transactionGroupID uuid.UUID

	err := s.TxManager.RunInTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		walletSender, err := s.WalletRepository.FindByUserID(ctx, tx, input.SenderID)
		if err != nil {
			return err
		}

		// Insufficient Balance
		if walletSender.Balance < input.Amount {
			return ErrInsufficientBalance
		}

		receiever, err := s.UserRepository.FindByEmail(ctx, tx, input.ReceieverEmail)
		if err != nil {
			return ErrReceiverEmailNotFound
		}

		if receiever.ID == input.SenderID {
			return ErrTransferSelf
		}

		walletReceiever, err := s.WalletRepository.FindByUserID(ctx, tx, receiever.ID)
		if err != nil {
			return err
		}

		transactionGroupID = uuid.New()

		transactions := []*domain.Transaction{
			{
				ID:                 uuid.New(),
				WalletID:           walletSender.ID,
				TransactionGroupID: transactionGroupID,
				Type:               domain.TransactionTypeTransfer,
				Direction:          domain.TransactionDirectionDebit,
				Amount:             input.Amount,
				Status:             domain.TransactionStatusSuccess,
				Description:        input.Description,
			},
			{
				ID:                 uuid.New(),
				WalletID:           walletReceiever.ID,
				TransactionGroupID: transactionGroupID,
				Type:               domain.TransactionTypeTransfer,
				Direction:          domain.TransactionDirectionCredit,
				Amount:             input.Amount,
				Status:             domain.TransactionStatusSuccess,
				Description:        input.Description,
			},
		}

		err = s.TransactionRepository.CreateBatch(ctx, tx, transactions)
		if err != nil {
			return err
		}

		balanceDeductSender := walletSender.Balance - input.Amount
		err = s.WalletRepository.UpdateBalance(ctx, tx, walletSender.ID, balanceDeductSender)
		if err != nil {
			return err
		}

		balanceAddReceiver := walletReceiever.Balance + input.Amount
		err = s.WalletRepository.UpdateBalance(ctx, tx, walletReceiever.ID, balanceAddReceiver)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return uuid.Nil, err
	}

	return transactionGroupID, err
}

type WalletTransferExternalInput struct {
	UserID                uuid.UUID
	ExternalBankName      string
	ExternalAccountNumber string
	Amount                float64
	Description           string
}

func (s *WalletServiceImpl) TransferExternal(ctx context.Context, input WalletTransferExternalInput) (*domain.Transaction, error) {
	var transaction domain.Transaction
	var wallet *domain.Wallet

	err := s.TxManager.RunInTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		walletResult, err := s.WalletRepository.FindByUserID(ctx, tx, input.UserID)
		if err != nil {
			return err
		}

		wallet = walletResult

		if wallet.Balance < input.Amount {
			return ErrInsufficientBalance
		}

		transaction = domain.Transaction{
			ID:                 uuid.New(),
			WalletID:           wallet.ID,
			TransactionGroupID: uuid.New(),
			Type:               domain.TransactionTypeWithdrawal,
			Direction:          domain.TransactionDirectionDebit,
			Amount:             input.Amount,
			Status:             domain.TransactionStatusPending,
			Description:        input.Description,
		}

		err = s.TransactionRepository.Create(ctx, tx, &transaction)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// Call external API concurrently and handle result asynchronously
	go func() {
		// Disini call API harusnya
		response := 200 // contoh sukses

		if response == 200 { // Sukses
			err := s.TxManager.RunInTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error {
				err := s.TransactionRepository.UpdateStatus(ctx, tx, transaction.ID, domain.TransactionStatusSuccess)
				if err != nil {
					return err
				}

				balanceDeduct := wallet.Balance - transaction.Amount

				err = s.WalletRepository.UpdateBalance(ctx, tx, transaction.WalletID, balanceDeduct)
				if err != nil {
					return err
				}

				return nil
			})
			_ = err // log error harusnya
		} else { // Failed
			err := s.TxManager.RunInTx(context.Background(), func(ctx context.Context, tx *sql.Tx) error {
				err := s.TransactionRepository.UpdateStatus(context.Background(), tx, transaction.ID, domain.TransactionStatusFailed)
				if err != nil {
					return err
				}

				return nil
			})
			_ = err // log error harusnya
		}
	}()

	return &transaction, nil
}
