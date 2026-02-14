//go:build integration
// +build integration

package webpayplus

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestTransaction_Create_Integration(t *testing.T) {
	tx := TransactionBuilder.BuildForIntegration(DefaultCommerceCode, DefaultAPIKey)
	buyOrder := fmt.Sprintf("order-%d", time.Now().UnixNano())
	sessionID := fmt.Sprintf("session-%d", time.Now().UnixNano())

	resp, err := tx.Create(context.Background(), buyOrder, sessionID, 1000, "https://example.com/return")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.Token == "" {
		t.Fatal("expected token to be set")
	}
	if resp.URL == "" {
		t.Fatal("expected url to be set")
	}
}
