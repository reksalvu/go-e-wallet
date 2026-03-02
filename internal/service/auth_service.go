package service

import (
	"context"
	"database/sql"
	"go-e-wallet/internal/db"
	"go-e-wallet/internal/domain"
	"go-e-wallet/internal/repository"
	pkg_jwt "go-e-wallet/pkg/jwt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(ctx context.Context, input AuthRegisterInput) (*domain.User, error)
	Login(ctx context.Context, input AuthLoginInput) (string, error)
	GetProfile(ctx context.Context, userID uuid.UUID) (*domain.User, error)
}

type AuthServiceImpl struct {
	UserRepository repository.UserRepository
	TxManager      db.TxManager
	JWTSecret      []byte
}

func NewAuthService(txManager db.TxManager, userRepository repository.UserRepository, JWTSecret []byte) AuthService {
	return &AuthServiceImpl{
		UserRepository: userRepository,
		TxManager:      txManager,
		JWTSecret:      JWTSecret,
	}
}

type AuthRegisterInput struct {
	Name     string
	Email    string
	Password string
}

func (s *AuthServiceImpl) Register(ctx context.Context, input AuthRegisterInput) (*domain.User, error) {
	user := &domain.User{
		ID:    uuid.New(),
		Name:  input.Name,
		Email: input.Email,
	}

	password := []byte(input.Password)
	hashedPassword, err := bcrypt.GenerateFromPassword(password, bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user.Password = string(hashedPassword)

	err = s.TxManager.RunInTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		err := s.UserRepository.Save(ctx, tx, user)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return user, nil
}

type AuthLoginInput struct {
	Email    string
	Password string
}

func (s *AuthServiceImpl) Login(ctx context.Context, input AuthLoginInput) (string, error) {
	var tokenString string
	var user domain.User

	err := s.TxManager.RunInTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		userResult, err := s.UserRepository.FindByEmail(ctx, tx, input.Email)
		if err != nil {
			if err != domain.ErrUserNotFound {
				return err
			}
		}

		if userResult == nil {
			return ErrWrongEmailPassword
		}

		user = *userResult

		return nil
	})

	if err != nil {
		return tokenString, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))
	if err != nil {
		return tokenString, ErrWrongEmailPassword
	}

	claims := pkg_jwt.CustomClaims{
		UserID: user.ID,
		Name:   user.Name,
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user-auth",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(60 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "myapp",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err = token.SignedString(s.JWTSecret)
	if err != nil {
		return tokenString, err
	}

	return tokenString, nil
}

func (s *AuthServiceImpl) GetProfile(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	var user *domain.User

	err := s.TxManager.RunInTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		userResult, err := s.UserRepository.FindByID(ctx, tx, userID)
		if err != nil {
			return err
		}

		user = userResult

		return nil
	})

	if err != nil {
		return nil, err
	}

	return user, nil
}
