package common

import "fmt"

// TransbankError represents a base error from the Transbank API.
type TransbankError struct {
	Message    string
	Code       int
	StatusCode int
}

func (e *TransbankError) Error() string {
	if e.Code != 0 {
		return fmt.Sprintf("transbank error (code %d, status %d): %s", e.Code, e.StatusCode, e.Message)
	}
	return fmt.Sprintf("transbank error (status %d): %s", e.StatusCode, e.Message)
}

// NewTransbankError creates a new TransbankError.
func NewTransbankError(message string, code, statusCode int) *TransbankError {
	return &TransbankError{
		Message:    message,
		Code:       code,
		StatusCode: statusCode,
	}
}

// TransactionCreateError represents an error during transaction creation.
type TransactionCreateError struct {
	*TransbankError
}

// NewTransactionCreateError creates a new TransactionCreateError.
func NewTransactionCreateError(message string, code, statusCode int) *TransactionCreateError {
	return &TransactionCreateError{
		TransbankError: NewTransbankError(message, code, statusCode),
	}
}

func (e *TransactionCreateError) Error() string {
	return fmt.Sprintf("transaction create error: %s", e.TransbankError.Error())
}

// TransactionCommitError represents an error during transaction commit.
type TransactionCommitError struct {
	*TransbankError
}

// NewTransactionCommitError creates a new TransactionCommitError.
func NewTransactionCommitError(message string, code, statusCode int) *TransactionCommitError {
	return &TransactionCommitError{
		TransbankError: NewTransbankError(message, code, statusCode),
	}
}

func (e *TransactionCommitError) Error() string {
	return fmt.Sprintf("transaction commit error: %s", e.TransbankError.Error())
}

// TransactionStatusError represents an error when getting transaction status.
type TransactionStatusError struct {
	*TransbankError
}

// NewTransactionStatusError creates a new TransactionStatusError.
func NewTransactionStatusError(message string, code, statusCode int) *TransactionStatusError {
	return &TransactionStatusError{
		TransbankError: NewTransbankError(message, code, statusCode),
	}
}

func (e *TransactionStatusError) Error() string {
	return fmt.Sprintf("transaction status error: %s", e.TransbankError.Error())
}

// TransactionRefundError represents an error during transaction refund.
type TransactionRefundError struct {
	*TransbankError
}

// NewTransactionRefundError creates a new TransactionRefundError.
func NewTransactionRefundError(message string, code, statusCode int) *TransactionRefundError {
	return &TransactionRefundError{
		TransbankError: NewTransbankError(message, code, statusCode),
	}
}

func (e *TransactionRefundError) Error() string {
	return fmt.Sprintf("transaction refund error: %s", e.TransbankError.Error())
}
