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

// TestRegister_Success tests successful register user
func TestRegister_Success(t *testing.T) {
	mockTxManager := new(MockTxManager)
	mockUserRepository := new(MockUserRepository)

	userExpected := &domain.User{
		Name:  "test",
		Email: "test@example.com",
	}

	mockTxManager.On("RunInTx", mock.Anything, mock.Anything).Return(nil)
	mockUserRepository.On("Save", mock.Anything, mock.Anything, mock.MatchedBy(func(u *domain.User) bool {
		return u.Name == userExpected.Name && u.Email == userExpected.Email
	})).Return(nil)

	authService := &service.AuthServiceImpl{
		TxManager:      mockTxManager,
		UserRepository: mockUserRepository,
	}

	input := service.AuthRegisterInput{
		Name:     "test",
		Email:    "test@example.com",
		Password: "rahasia",
	}

	user, err := authService.Register(context.Background(), input)

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, userExpected.Email, user.Email)
	mockTxManager.AssertExpectations(t)
	mockUserRepository.AssertExpectations(t)
}

// TestRegister_EmailExists tests failed email already exists
func TestRegister_EmailExists(t *testing.T) {
	mockTxManager := new(MockTxManager)
	mockUserRepository := new(MockUserRepository)

	userExpected := &domain.User{
		Name:  "test",
		Email: "test@example.com",
	}

	mockTxManager.On("RunInTx", mock.Anything, mock.Anything).Return(nil)
	mockUserRepository.On("Save", mock.Anything, mock.Anything, mock.MatchedBy(func(u *domain.User) bool {
		return u.Name == userExpected.Name && u.Email == userExpected.Email
	})).Return(domain.ErrEmailAlreadyExists)

	authService := &service.AuthServiceImpl{
		TxManager:      mockTxManager,
		UserRepository: mockUserRepository,
	}

	input := service.AuthRegisterInput{
		Name:     "test",
		Email:    "test@example.com",
		Password: "rahasia",
	}

	user, err := authService.Register(context.Background(), input)

	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Equal(t, err, domain.ErrEmailAlreadyExists)
	mockTxManager.AssertExpectations(t)
	mockUserRepository.AssertExpectations(t)
}

// TestLogin_Success tests successful login
func TestLogin_Success(t *testing.T) {
	mockTxManager := new(MockTxManager)
	mockUserRepository := new(MockUserRepository)

	userExpected := &domain.User{
		Email:    "test@example.com",
		Password: "$2a$10$kxc9FIDUVynenfXe7VstWOZnheMpBmz2adBwGNRLhi1QXZIoHCtNy",
	}

	mockTxManager.On("RunInTx", mock.Anything, mock.Anything).Return(nil)
	mockUserRepository.On("FindByEmail", mock.Anything, mock.Anything, userExpected.Email).Return(userExpected, nil)

	authService := &service.AuthServiceImpl{
		TxManager:      mockTxManager,
		UserRepository: mockUserRepository,
	}

	input := service.AuthLoginInput{
		Email:    "test@example.com",
		Password: "rahasia",
	}

	token, err := authService.Login(context.Background(), input)

	assert.NoError(t, err)
	assert.NotEqual(t, "", token)
	mockTxManager.AssertExpectations(t)
	mockUserRepository.AssertExpectations(t)
}

// TestLogin_WrongEmailPassword tests failed wrong email or password
func TestLogin_WrongEmailPassword(t *testing.T) {
	mockTxManager := new(MockTxManager)
	mockUserRepository := new(MockUserRepository)

	userExpected := &domain.User{
		Email: "test@example.com",
	}

	mockTxManager.On("RunInTx", mock.Anything, mock.Anything).Return(nil)
	mockUserRepository.On("FindByEmail", mock.Anything, mock.Anything, userExpected.Email).Return(nil, service.ErrWrongEmailPassword)

	authService := &service.AuthServiceImpl{
		TxManager:      mockTxManager,
		UserRepository: mockUserRepository,
	}

	input := service.AuthLoginInput{
		Email:    "test@example.com",
		Password: "salah",
	}

	token, err := authService.Login(context.Background(), input)

	assert.Error(t, err)
	assert.Equal(t, "", token)
	assert.Equal(t, err, service.ErrWrongEmailPassword)
	mockTxManager.AssertExpectations(t)
	mockUserRepository.AssertExpectations(t)
}

// TestGetProfile_Success tests successful get profile
func TestGetProfile_Success(t *testing.T) {
	mockTxManager := new(MockTxManager)
	mockUserRepository := new(MockUserRepository)

	userExpected := &domain.User{
		ID:    uuid.New(),
		Email: "test@example.com",
	}

	mockTxManager.On("RunInTx", mock.Anything, mock.Anything).Return(nil)
	mockUserRepository.On("FindByID", mock.Anything, mock.Anything, userExpected.ID).Return(userExpected, nil)

	authService := &service.AuthServiceImpl{
		TxManager:      mockTxManager,
		UserRepository: mockUserRepository,
	}

	user, err := authService.GetProfile(context.Background(), userExpected.ID)

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, userExpected.ID, user.ID)
	mockTxManager.AssertExpectations(t)
	mockUserRepository.AssertExpectations(t)
}

// TestGetProfile_UserNotFound tests failed user not found
func TestGetProfile_UserNotFound(t *testing.T) {
	mockTxManager := new(MockTxManager)
	mockUserRepository := new(MockUserRepository)

	userExpected := &domain.User{
		ID: uuid.New(),
	}

	mockTxManager.On("RunInTx", mock.Anything, mock.Anything).Return(nil)
	mockUserRepository.On("FindByID", mock.Anything, mock.Anything, userExpected.ID).Return(nil, domain.ErrUserNotFound)

	authService := &service.AuthServiceImpl{
		TxManager:      mockTxManager,
		UserRepository: mockUserRepository,
	}

	user, err := authService.GetProfile(context.Background(), userExpected.ID)

	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Equal(t, err, domain.ErrUserNotFound)
	mockTxManager.AssertExpectations(t)
	mockUserRepository.AssertExpectations(t)
}
