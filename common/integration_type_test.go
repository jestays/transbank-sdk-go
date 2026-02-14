package common

import "testing"

func TestIntegrationType_String_Integration(t *testing.T) {
	if Integration.String() != "integration" {
		t.Fatalf("unexpected string: %s", Integration.String())
	}
}

func TestIntegrationType_String_Production(t *testing.T) {
	if Production.String() != "production" {
		t.Fatalf("unexpected string: %s", Production.String())
	}
}

func TestIntegrationType_String_Unknown(t *testing.T) {
	unknown := IntegrationType(99)
	if unknown.String() != "unknown" {
		t.Fatalf("unexpected string: %s", unknown.String())
	}
}

func TestWebpayHost_Integration(t *testing.T) {
	if WebpayHost(Integration) != "https://webpay3gint.transbank.cl" {
		t.Fatalf("unexpected host: %s", WebpayHost(Integration))
	}
}

func TestWebpayHost_Production(t *testing.T) {
	if WebpayHost(Production) != "https://webpay3g.transbank.cl" {
		t.Fatalf("unexpected host: %s", WebpayHost(Production))
	}
}

func TestWebpayHost_Default(t *testing.T) {
	unknown := IntegrationType(99)
	if WebpayHost(unknown) != "https://webpay3gint.transbank.cl" {
		t.Fatalf("unexpected host: %s", WebpayHost(unknown))
	}
}
