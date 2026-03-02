package test

import (
	"context"
	"database/sql"
	"go-e-wallet/internal/db"
	"go-e-wallet/internal/domain"
	"go-e-wallet/internal/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

var (
	_ repository.WalletRepository      = (*MockWalletRepository)(nil)
	_ repository.TransactionRepository = (*MockTransactionRepository)(nil)
	_ repository.UserRepository        = (*MockUserRepository)(nil)
	_ db.TxManager                     = (*MockTxManager)(nil)
)

// ============================================================================
// Mock Repositories
// ============================================================================

type MockWalletRepository struct {
	mock.Mock
}

func (m *MockWalletRepository) FindByUserID(ctx context.Context, tx *sql.Tx, userID uuid.UUID) (*domain.Wallet, error) {
	args := m.Called(ctx, tx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Wallet), args.Error(1)
}

func (m *MockWalletRepository) FindByID(ctx context.Context, tx *sql.Tx, id uuid.UUID) (*domain.Wallet, error) {
	args := m.Called(ctx, tx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Wallet), args.Error(1)
}

func (m *MockWalletRepository) UpdateBalance(ctx context.Context, tx *sql.Tx, walletID uuid.UUID, balance float64) error {
	return m.Called(ctx, tx, walletID, balance).Error(0)
}

type MockTransactionRepository struct {
	mock.Mock
}

func (m *MockTransactionRepository) Create(ctx context.Context, tx *sql.Tx, transaction *domain.Transaction) error {
	return m.Called(ctx, tx, transaction).Error(0)
}

func (m *MockTransactionRepository) CreateBatch(ctx context.Context, tx *sql.Tx, transactions []*domain.Transaction) error {
	return m.Called(ctx, tx, transactions).Error(0)
}

func (m *MockTransactionRepository) FindByID(ctx context.Context, tx *sql.Tx, id uuid.UUID) (*domain.Transaction, error) {
	args := m.Called(ctx, tx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Transaction), args.Error(1)
}

func (m *MockTransactionRepository) FindByWalletID(ctx context.Context, tx *sql.Tx, walletID uuid.UUID, page int, limit int) (*domain.TransactionPage, error) {
	args := m.Called(ctx, tx, walletID, page, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.TransactionPage), args.Error(1)
}

func (m *MockTransactionRepository) UpdateStatus(ctx context.Context, tx *sql.Tx, transactionID uuid.UUID, status domain.TransactionStatus) error {
	return m.Called(ctx, tx, transactionID, status).Error(0)
}

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Save(ctx context.Context, tx *sql.Tx, user *domain.User) error {
	return m.Called(ctx, tx, user).Error(0)
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, tx *sql.Tx, email string) (*domain.User, error) {
	args := m.Called(ctx, tx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) FindByID(ctx context.Context, tx *sql.Tx, id uuid.UUID) (*domain.User, error) {
	args := m.Called(ctx, tx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

// ============================================================================
// Mock TxManager
// ============================================================================

type MockTxManager struct {
	mock.Mock
}

func (m *MockTxManager) RunInTx(ctx context.Context, fn func(context.Context, *sql.Tx) error) error {
	args := m.Called(ctx, fn)
	if fn != nil {
		err := fn(ctx, nil)
		if err != nil {
			return err
		}
	}
	return args.Error(0)
}
