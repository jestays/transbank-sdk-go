package common

import (
	"strings"
	"time"
)

const (
	// DefaultTimeout is the default HTTP client timeout.
	DefaultTimeout = 30 * time.Second

	// HeaderCommerceCode is the header name for the commerce code.
	HeaderCommerceCode = "Tbk-Api-Key-Id"
	// HeaderAPIKey is the header name for the API key.
	HeaderAPIKey = "Tbk-Api-Key-Secret"
)

// WebpayOptions holds the configuration for Webpay API requests.
type WebpayOptions struct {
	CommerceCode    string
	APIKey          string
	IntegrationType IntegrationType
	Timeout         time.Duration
	baseURLOverride string
}

// NewWebpayOptions creates a new WebpayOptions with the given parameters.
func NewWebpayOptions(commerceCode, apiKey string, integrationType IntegrationType) *WebpayOptions {
	return &WebpayOptions{
		CommerceCode:    commerceCode,
		APIKey:          apiKey,
		IntegrationType: integrationType,
		Timeout:         DefaultTimeout,
	}
}

// WithTimeout sets a custom timeout for the HTTP client.
func (o *WebpayOptions) WithTimeout(timeout time.Duration) *WebpayOptions {
	o.Timeout = timeout
	return o
}

// WithBaseURL sets a custom base URL for the API.
func (o *WebpayOptions) WithBaseURL(baseURL string) *WebpayOptions {
	o.baseURLOverride = strings.TrimSpace(baseURL)
	return o
}

// BaseURL returns the base URL for the API based on the integration type.
func (o *WebpayOptions) BaseURL() string {
	if o != nil {
		if strings.TrimSpace(o.baseURLOverride) != "" {
			return strings.TrimRight(o.baseURLOverride, "/")
		}
	}
	return WebpayHost(o.IntegrationType)
}

// IsEmpty returns true if the options are not properly configured.
func (o *WebpayOptions) IsEmpty() bool {
	return o == nil || (o.CommerceCode == "" && o.APIKey == "")
}
