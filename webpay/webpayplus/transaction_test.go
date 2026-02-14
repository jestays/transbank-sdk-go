package webpayplus

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jestays/transbank-sdk-go/common"
)

type capturedRequest struct {
	method  string
	path    string
	headers http.Header
	body    []byte
}

func newTestTransaction(status int, responseBody string) (*Transaction, <-chan capturedRequest, func()) {
	reqCh := make(chan capturedRequest, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		reqCh <- capturedRequest{
			method:  r.Method,
			path:    r.URL.Path,
			headers: r.Header.Clone(),
			body:    body,
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(responseBody))
	}))

	opts := common.NewWebpayOptions("commerce", "apikey", common.Integration).WithBaseURL(server.URL)
	tx := NewTransaction(opts)
	return tx, reqCh, server.Close
}

func TestTransactionBuilder_BuildForIntegration(t *testing.T) {
	tx := TransactionBuilder.BuildForIntegration("commerce", "apikey")
	if tx.options.CommerceCode != "commerce" {
		t.Fatalf("unexpected commerce code: %s", tx.options.CommerceCode)
	}
	if tx.options.APIKey != "apikey" {
		t.Fatalf("unexpected api key: %s", tx.options.APIKey)
	}
	if tx.options.IntegrationType != common.Integration {
		t.Fatalf("unexpected integration type: %v", tx.options.IntegrationType)
	}
	if tx.requestService == nil {
		t.Fatal("expected request service to be set")
	}
}

func TestTransactionBuilder_BuildForProduction(t *testing.T) {
	tx := TransactionBuilder.BuildForProduction("commerce", "apikey")
	if tx.options.IntegrationType != common.Production {
		t.Fatalf("unexpected integration type: %v", tx.options.IntegrationType)
	}
}

func TestNewTransaction(t *testing.T) {
	opts := common.NewWebpayOptions("commerce", "apikey", common.Integration)
	tx := NewTransaction(opts)
	if tx.options != opts {
		t.Fatal("expected transaction to reuse options")
	}
}

func TestTransaction_Create_ValidationErrors(t *testing.T) {
	tx := NewTransaction(common.NewWebpayOptions("commerce", "apikey", common.Integration))
	cases := []struct {
		name      string
		buyOrder  string
		sessionID string
		amount    float64
		returnURL string
		field     string
	}{
		{name: "buy order", buyOrder: "", sessionID: "session", amount: 1000, returnURL: "https://return", field: "buy_order"},
		{name: "session", buyOrder: "order", sessionID: "", amount: 1000, returnURL: "https://return", field: "session_id"},
		{name: "return url", buyOrder: "order", sessionID: "session", amount: 1000, returnURL: "", field: "return_url"},
		{name: "amount", buyOrder: "order", sessionID: "session", amount: 0, returnURL: "https://return", field: "amount"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tx.Create(context.Background(), tc.buyOrder, tc.sessionID, tc.amount, tc.returnURL)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			var createErr *common.TransactionCreateError
			if !errors.As(err, &createErr) {
				t.Fatalf("expected TransactionCreateError, got %T", err)
			}
			if !strings.Contains(createErr.Message, tc.field) {
				t.Fatalf("unexpected message: %s", createErr.Message)
			}
		})
	}
}

func TestTransaction_Commit_ValidationError(t *testing.T) {
	tx := NewTransaction(common.NewWebpayOptions("commerce", "apikey", common.Integration))
	_, err := tx.Commit(context.Background(), "")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var commitErr *common.TransactionCommitError
	if !errors.As(err, &commitErr) {
		t.Fatalf("expected TransactionCommitError, got %T", err)
	}
}

func TestTransaction_Status_ValidationError(t *testing.T) {
	tx := NewTransaction(common.NewWebpayOptions("commerce", "apikey", common.Integration))
	_, err := tx.Status(context.Background(), "")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var statusErr *common.TransactionStatusError
	if !errors.As(err, &statusErr) {
		t.Fatalf("expected TransactionStatusError, got %T", err)
	}
}

func TestTransaction_Refund_ValidationErrors(t *testing.T) {
	tx := NewTransaction(common.NewWebpayOptions("commerce", "apikey", common.Integration))
	cases := []struct {
		name   string
		token  string
		amount float64
		field  string
	}{
		{name: "token", token: "", amount: 1000, field: "token"},
		{name: "amount", token: "token", amount: 0, field: "amount"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tx.Refund(context.Background(), tc.token, tc.amount)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			var refundErr *common.TransactionRefundError
			if !errors.As(err, &refundErr) {
				t.Fatalf("expected TransactionRefundError, got %T", err)
			}
			if !strings.Contains(refundErr.Message, tc.field) {
				t.Fatalf("unexpected message: %s", refundErr.Message)
			}
		})
	}
}

func TestTransaction_Create_Success(t *testing.T) {
	tx, reqCh, closeServer := newTestTransaction(http.StatusOK, `{"token":"token123","url":"https://redirect"}`)
	defer closeServer()

	resp, err := tx.Create(context.Background(), "order", "session", 1000, "https://return")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.Token != "token123" || resp.URL != "https://redirect" {
		t.Fatalf("unexpected response: %+v", resp)
	}

	request := <-reqCh
	if request.method != http.MethodPost {
		t.Fatalf("unexpected method: %s", request.method)
	}
	if request.path != createEndpoint {
		t.Fatalf("unexpected path: %s", request.path)
	}
	var payload createRequest
	if err := json.Unmarshal(request.body, &payload); err != nil {
		t.Fatalf("failed to decode request: %v", err)
	}
	if payload.BuyOrder != "order" || payload.SessionID != "session" || payload.Amount != 1000 || payload.ReturnURL != "https://return" {
		t.Fatalf("unexpected payload: %+v", payload)
	}
}

func TestTransaction_Create_APIError(t *testing.T) {
	tx, _, closeServer := newTestTransaction(http.StatusBadRequest, `{"error_message":"bad request"}`)
	defer closeServer()

	_, err := tx.Create(context.Background(), "order", "session", 1000, "https://return")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var createErr *common.TransactionCreateError
	if !errors.As(err, &createErr) {
		t.Fatalf("expected TransactionCreateError, got %T", err)
	}
	if createErr.Message != "bad request" {
		t.Fatalf("unexpected message: %s", createErr.Message)
	}
	if createErr.StatusCode != http.StatusBadRequest {
		t.Fatalf("unexpected status: %d", createErr.StatusCode)
	}
}

func TestTransaction_Commit_Success(t *testing.T) {
	response := `{"status":"AUTHORIZED","amount":1000,"buy_order":"order","session_id":"session","authorization_code":"123456"}`
	tx, reqCh, closeServer := newTestTransaction(http.StatusOK, response)
	defer closeServer()

	resp, err := tx.Commit(context.Background(), "token123")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.Status != "AUTHORIZED" || resp.Amount != 1000 || resp.AuthorizationCode != "123456" {
		t.Fatalf("unexpected response: %+v", resp)
	}

	request := <-reqCh
	if request.method != http.MethodPut {
		t.Fatalf("unexpected method: %s", request.method)
	}
	if request.path != "/rswebpaytransaction/api/webpay/v1.2/transactions/token123" {
		t.Fatalf("unexpected path: %s", request.path)
	}
}

func TestTransaction_Status_Success(t *testing.T) {
	response := `{"status":"AUTHORIZED","amount":1000,"buy_order":"order","session_id":"session"}`
	tx, reqCh, closeServer := newTestTransaction(http.StatusOK, response)
	defer closeServer()

	resp, err := tx.Status(context.Background(), "token123")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.Status != "AUTHORIZED" || resp.Amount != 1000 {
		t.Fatalf("unexpected response: %+v", resp)
	}

	request := <-reqCh
	if request.method != http.MethodGet {
		t.Fatalf("unexpected method: %s", request.method)
	}
	if request.path != "/rswebpaytransaction/api/webpay/v1.2/transactions/token123" {
		t.Fatalf("unexpected path: %s", request.path)
	}
}

func TestTransaction_Refund_Success(t *testing.T) {
	response := `{"type":"REVERSED","authorization_code":"123456","authorization_date":"2024-01-01","nullified_amount":1000,"balance":0,"response_code":0}`
	tx, reqCh, closeServer := newTestTransaction(http.StatusOK, response)
	defer closeServer()

	resp, err := tx.Refund(context.Background(), "token123", 1000)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.Type != "REVERSED" || resp.NullifiedAmount != 1000 {
		t.Fatalf("unexpected response: %+v", resp)
	}

	request := <-reqCh
	if request.method != http.MethodPost {
		t.Fatalf("unexpected method: %s", request.method)
	}
	if request.path != "/rswebpaytransaction/api/webpay/v1.2/transactions/token123/refunds" {
		t.Fatalf("unexpected path: %s", request.path)
	}
	var payload refundRequest
	if err := json.Unmarshal(request.body, &payload); err != nil {
		t.Fatalf("failed to decode request: %v", err)
	}
	if payload.Amount != 1000 {
		t.Fatalf("unexpected payload: %+v", payload)
	}
}
