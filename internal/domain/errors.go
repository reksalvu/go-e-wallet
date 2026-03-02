package domain

type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

var (
	ErrUserNotFound = &Error{
		Code:    "user_not_found",
		Message: "user not found",
	}

	ErrEmailAlreadyExists = &Error{
		Code:    "email_exists",
		Message: "email already exists",
	}

	ErrWalletNotFound = &Error{
		Code:    "wallet_not_found",
		Message: "wallet not found",
	}

	ErrTransactionNotFound = &Error{
		Code:    "transaction_not_found",
		Message: "transaction not found",
	}
)
