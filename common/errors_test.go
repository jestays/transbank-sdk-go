package common

import "testing"

func TestTransbankError_Error_WithCode(t *testing.T) {
	err := &TransbankError{Message: "oops", Code: 10, StatusCode: 400}
	expected := "transbank error (code 10, status 400): oops"
	if err.Error() != expected {
		t.Fatalf("unexpected error message: %s", err.Error())
	}
}

func TestTransbankError_Error_WithoutCode(t *testing.T) {
	err := &TransbankError{Message: "oops", Code: 0, StatusCode: 400}
	expected := "transbank error (status 400): oops"
	if err.Error() != expected {
		t.Fatalf("unexpected error message: %s", err.Error())
	}
}

func TestNewTransbankError(t *testing.T) {
	err := NewTransbankError("oops", 12, 500)
	if err.Message != "oops" {
		t.Fatalf("unexpected message: %s", err.Message)
	}
	if err.Code != 12 {
		t.Fatalf("unexpected code: %d", err.Code)
	}
	if err.StatusCode != 500 {
		t.Fatalf("unexpected status: %d", err.StatusCode)
	}
}

func TestTransactionCreateError_Error(t *testing.T) {
	err := NewTransactionCreateError("oops", 1, 400)
	expected := "transaction create error: transbank error (code 1, status 400): oops"
	if err.Error() != expected {
		t.Fatalf("unexpected error message: %s", err.Error())
	}
}

func TestTransactionCommitError_Error(t *testing.T) {
	err := NewTransactionCommitError("oops", 2, 400)
	expected := "transaction commit error: transbank error (code 2, status 400): oops"
	if err.Error() != expected {
		t.Fatalf("unexpected error message: %s", err.Error())
	}
}

func TestTransactionStatusError_Error(t *testing.T) {
	err := NewTransactionStatusError("oops", 3, 500)
	expected := "transaction status error: transbank error (code 3, status 500): oops"
	if err.Error() != expected {
		t.Fatalf("unexpected error message: %s", err.Error())
	}
}

func TestTransactionRefundError_Error(t *testing.T) {
	err := NewTransactionRefundError("oops", 4, 500)
	expected := "transaction refund error: transbank error (code 4, status 500): oops"
	if err.Error() != expected {
		t.Fatalf("unexpected error message: %s", err.Error())
	}
}
