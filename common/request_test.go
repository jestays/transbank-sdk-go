package common

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type capturedRequest struct {
	method  string
	path    string
	headers http.Header
	body    []byte
}

func newCaptureServer(status int, responseBody string) (*httptest.Server, <-chan capturedRequest) {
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
	return server, reqCh
}

func newTestService(baseURL string) *RequestService {
	opts := NewWebpayOptions("commerce", "apikey", Integration).WithBaseURL(baseURL)
	return NewRequestService(opts)
}

func TestRequestService_Get_Success(t *testing.T) {
	server, reqCh := newCaptureServer(http.StatusOK, `{"token":"abc","url":"https://example.com"}`)
	defer server.Close()

	service := newTestService(server.URL)
	var resp struct {
		Token string `json:"token"`
		URL   string `json:"url"`
	}

	if err := service.Get(context.Background(), "/test", &resp); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	request := <-reqCh
	if request.method != http.MethodGet {
		t.Fatalf("unexpected method: %s", request.method)
	}
	if request.path != "/test" {
		t.Fatalf("unexpected path: %s", request.path)
	}
	if request.headers.Get(HeaderCommerceCode) != "commerce" {
		t.Fatalf("unexpected commerce header: %s", request.headers.Get(HeaderCommerceCode))
	}
	if request.headers.Get(HeaderAPIKey) != "apikey" {
		t.Fatalf("unexpected api key header: %s", request.headers.Get(HeaderAPIKey))
	}
	if request.headers.Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected content type: %s", request.headers.Get("Content-Type"))
	}
	if resp.Token != "abc" || resp.URL != "https://example.com" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestRequestService_Post_Success(t *testing.T) {
	server, reqCh := newCaptureServer(http.StatusOK, `{"id":"123"}`)
	defer server.Close()

	service := newTestService(server.URL)
	var resp struct {
		ID string `json:"id"`
	}

	if err := service.Post(context.Background(), "/test", map[string]string{"foo": "bar"}, &resp); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	request := <-reqCh
	if request.method != http.MethodPost {
		t.Fatalf("unexpected method: %s", request.method)
	}
	var payload map[string]string
	if err := json.Unmarshal(request.body, &payload); err != nil {
		t.Fatalf("failed to decode request: %v", err)
	}
	if payload["foo"] != "bar" {
		t.Fatalf("unexpected payload: %v", payload)
	}
	if resp.ID != "123" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestRequestService_Put_Success(t *testing.T) {
	server, reqCh := newCaptureServer(http.StatusOK, `{"status":"ok"}`)
	defer server.Close()

	service := newTestService(server.URL)
	var resp struct {
		Status string `json:"status"`
	}

	if err := service.Put(context.Background(), "/test", map[string]string{"foo": "bar"}, &resp); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	request := <-reqCh
	if request.method != http.MethodPut {
		t.Fatalf("unexpected method: %s", request.method)
	}
	if resp.Status != "ok" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestRequestService_Delete_Success(t *testing.T) {
	server, reqCh := newCaptureServer(http.StatusOK, `{"deleted":true}`)
	defer server.Close()

	service := newTestService(server.URL)
	var resp struct {
		Deleted bool `json:"deleted"`
	}

	if err := service.Delete(context.Background(), "/test", &resp); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	request := <-reqCh
	if request.method != http.MethodDelete {
		t.Fatalf("unexpected method: %s", request.method)
	}
	if resp.Deleted != true {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestRequestService_HandlesAPIError_JSON(t *testing.T) {
	server, _ := newCaptureServer(http.StatusBadRequest, `{"error_message":"bad request"}`)
	defer server.Close()

	service := newTestService(server.URL)
	err := service.Get(context.Background(), "/test", nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var tbErr *TransbankError
	if !errors.As(err, &tbErr) {
		t.Fatalf("expected TransbankError, got %T", err)
	}
	if tbErr.Message != "bad request" {
		t.Fatalf("unexpected message: %s", tbErr.Message)
	}
	if tbErr.StatusCode != http.StatusBadRequest {
		t.Fatalf("unexpected status: %d", tbErr.StatusCode)
	}
}

func TestRequestService_HandlesAPIError_InvalidJSON(t *testing.T) {
	server, _ := newCaptureServer(http.StatusInternalServerError, "oops")
	defer server.Close()

	service := newTestService(server.URL)
	err := service.Get(context.Background(), "/test", nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var tbErr *TransbankError
	if !errors.As(err, &tbErr) {
		t.Fatalf("expected TransbankError, got %T", err)
	}
	if tbErr.Message != "oops" {
		t.Fatalf("unexpected message: %s", tbErr.Message)
	}
	if tbErr.StatusCode != http.StatusInternalServerError {
		t.Fatalf("unexpected status: %d", tbErr.StatusCode)
	}
}

func TestRequestService_InvalidJSONResponse(t *testing.T) {
	server, _ := newCaptureServer(http.StatusOK, "not-json")
	defer server.Close()

	service := newTestService(server.URL)
	var resp struct {
		ID string `json:"id"`
	}

	err := service.Get(context.Background(), "/test", &resp)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "error decoding response") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRequestService_InvalidRequestBody(t *testing.T) {
	service := newTestService("http://example.com")
	err := service.Post(context.Background(), "/test", func() {}, nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "error serializing request body") {
		t.Fatalf("unexpected error: %v", err)
	}
}
