package common

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// APIErrorResponse represents an error response from the Transbank API.
type APIErrorResponse struct {
	ErrorMessage string `json:"error_message"`
}

// RequestService handles HTTP requests to the Transbank API.
type RequestService struct {
	httpClient *http.Client
	options    *WebpayOptions
}

// NewRequestService creates a new RequestService with the given options.
func NewRequestService(options *WebpayOptions) *RequestService {
	return &RequestService{
		httpClient: &http.Client{Timeout: options.Timeout},
		options:    options,
	}
}

// Get performs a GET request to the specified endpoint.
func (r *RequestService) Get(ctx context.Context, endpoint string, result interface{}) error {
	return r.doRequest(ctx, http.MethodGet, endpoint, nil, result)
}

// Post performs a POST request to the specified endpoint.
func (r *RequestService) Post(ctx context.Context, endpoint string, body interface{}, result interface{}) error {
	return r.doRequest(ctx, http.MethodPost, endpoint, body, result)
}

// Put performs a PUT request to the specified endpoint.
func (r *RequestService) Put(ctx context.Context, endpoint string, body interface{}, result interface{}) error {
	return r.doRequest(ctx, http.MethodPut, endpoint, body, result)
}

// Delete performs a DELETE request to the specified endpoint.
func (r *RequestService) Delete(ctx context.Context, endpoint string, result interface{}) error {
	return r.doRequest(ctx, http.MethodDelete, endpoint, nil, result)
}

func (r *RequestService) doRequest(ctx context.Context, method, endpoint string, body interface{}, result interface{}) error {
	var reqBody io.Reader

	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("error serializing request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	url := r.options.BaseURL() + endpoint

	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set(HeaderCommerceCode, r.options.CommerceCode)
	req.Header.Set(HeaderAPIKey, r.options.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("error performing request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error reading response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		var apiError APIErrorResponse
		if err := json.Unmarshal(respBody, &apiError); err != nil {
			return NewTransbankError(string(respBody), 0, resp.StatusCode)
		}
		return NewTransbankError(apiError.ErrorMessage, 0, resp.StatusCode)
	}

	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("error decoding response: %w", err)
		}
	}

	return nil
}
