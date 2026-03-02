package service

type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

var (
	ErrInsufficientBalance = &Error{
		Code:    "insufficient_balance",
		Message: "insufficient balance",
	}

	ErrReceiverEmailNotFound = &Error{
		Code:    "receiver_not_found",
		Message: "receiever not found",
	}

	ErrWrongEmailPassword = &Error{
		Code:    "wrong_email_password",
		Message: "wrong email or password",
	}

	ErrTransactionAlreadyProcessed = &Error{
		Code:    "tx_already_processed",
		Message: "transaction is already processed",
	}

	ErrTransferSelf = &Error{
		Code:    "transfer_self",
		Message: "cannot transfer to your self",
	}
)
