package common

import (
	"testing"
	"time"
)

func TestNewWebpayOptions(t *testing.T) {
	opts := NewWebpayOptions("commerce", "apikey", Integration)
	if opts.CommerceCode != "commerce" {
		t.Fatalf("unexpected commerce code: %s", opts.CommerceCode)
	}
	if opts.APIKey != "apikey" {
		t.Fatalf("unexpected api key: %s", opts.APIKey)
	}
	if opts.IntegrationType != Integration {
		t.Fatalf("unexpected integration type: %v", opts.IntegrationType)
	}
	if opts.Timeout != DefaultTimeout {
		t.Fatalf("unexpected timeout: %s", opts.Timeout)
	}
}

func TestWebpayOptions_WithTimeout(t *testing.T) {
	opts := NewWebpayOptions("commerce", "apikey", Integration)
	updated := opts.WithTimeout(10 * time.Second)
	if updated != opts {
		t.Fatal("expected WithTimeout to return same instance")
	}
	if opts.Timeout != 10*time.Second {
		t.Fatalf("unexpected timeout: %s", opts.Timeout)
	}
}

func TestWebpayOptions_WithBaseURL(t *testing.T) {
	opts := NewWebpayOptions("commerce", "apikey", Integration).WithBaseURL("http://example.com/")
	if opts.BaseURL() != "http://example.com" {
		t.Fatalf("unexpected base url: %s", opts.BaseURL())
	}
}

func TestWebpayOptions_BaseURL_Integration(t *testing.T) {
	opts := NewWebpayOptions("commerce", "apikey", Integration)
	if opts.BaseURL() != "https://webpay3gint.transbank.cl" {
		t.Fatalf("unexpected base url: %s", opts.BaseURL())
	}
}

func TestWebpayOptions_BaseURL_Production(t *testing.T) {
	opts := NewWebpayOptions("commerce", "apikey", Production)
	if opts.BaseURL() != "https://webpay3g.transbank.cl" {
		t.Fatalf("unexpected base url: %s", opts.BaseURL())
	}
}

func TestWebpayOptions_IsEmpty_Nil(t *testing.T) {
	var opts *WebpayOptions
	if !opts.IsEmpty() {
		t.Fatal("expected nil options to be empty")
	}
}

func TestWebpayOptions_IsEmpty_EmptyCredentials(t *testing.T) {
	opts := NewWebpayOptions("", "", Integration)
	if !opts.IsEmpty() {
		t.Fatal("expected empty credentials to be empty")
	}
}

func TestWebpayOptions_IsEmpty_ValidCredentials(t *testing.T) {
	opts := NewWebpayOptions("commerce", "", Integration)
	if opts.IsEmpty() {
		t.Fatal("expected non-empty credentials to not be empty")
	}
}
