package common

import "testing"

func TestValidationError_Error(t *testing.T) {
	err := &ValidationError{Field: "field", Message: "message"}
	if err.Error() != "validation error on field 'field': message" {
		t.Fatalf("unexpected error message: %s", err.Error())
	}
}

func TestHasTextWithMaxLength_ValidInput(t *testing.T) {
	if err := HasTextWithMaxLength("valid", 10, "field"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestHasTextWithMaxLength_EmptyString(t *testing.T) {
	err := HasTextWithMaxLength("", 5, "field")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	verr, ok := err.(*ValidationError)
	if !ok {
		t.Fatalf("expected ValidationError, got %T", err)
	}
	if verr.Field != "field" {
		t.Fatalf("unexpected field: %s", verr.Field)
	}
	if verr.Message != "cannot be empty" {
		t.Fatalf("unexpected message: %s", verr.Message)
	}
}

func TestHasTextWithMaxLength_OnlySpaces(t *testing.T) {
	err := HasTextWithMaxLength("   ", 5, "field")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestHasTextWithMaxLength_ExactMaxLength(t *testing.T) {
	if err := HasTextWithMaxLength("abc", 3, "field"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestHasTextWithMaxLength_ExceedsMaxLength(t *testing.T) {
	err := HasTextWithMaxLength("abcdef", 5, "field")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	verr, ok := err.(*ValidationError)
	if !ok {
		t.Fatalf("expected ValidationError, got %T", err)
	}
	if verr.Message != "exceeds maximum length of 5 characters (got 6)" {
		t.Fatalf("unexpected message: %s", verr.Message)
	}
}

func TestHasTextWithMaxLength_TrimsSpaces(t *testing.T) {
	if err := HasTextWithMaxLength("  abc  ", 3, "field"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestHasPositiveAmount_ValidAmount(t *testing.T) {
	if err := HasPositiveAmount(1, "amount"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestHasPositiveAmount_Zero(t *testing.T) {
	err := HasPositiveAmount(0, "amount")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	verr, ok := err.(*ValidationError)
	if !ok {
		t.Fatalf("expected ValidationError, got %T", err)
	}
	if verr.Message != "must be greater than zero" {
		t.Fatalf("unexpected message: %s", verr.Message)
	}
}

func TestHasPositiveAmount_Negative(t *testing.T) {
	err := HasPositiveAmount(-1, "amount")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
