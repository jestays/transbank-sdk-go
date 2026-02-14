// Package common provides shared types and utilities for the Transbank SDK.
package common

// IntegrationType represents the environment type for API calls.
type IntegrationType int

const (
	// Integration is the test/sandbox environment.
	Integration IntegrationType = iota
	// Production is the live/production environment.
	Production
)

// String returns the string representation of the IntegrationType.
func (i IntegrationType) String() string {
	switch i {
	case Integration:
		return "integration"
	case Production:
		return "production"
	default:
		return "unknown"
	}
}

const (
	webpayIntegrationHost = "https://webpay3gint.transbank.cl"
	webpayProductionHost  = "https://webpay3g.transbank.cl"
)

// WebpayHost returns the base URL for the Webpay API based on the integration type.
func WebpayHost(integrationType IntegrationType) string {
	switch integrationType {
	case Production:
		return webpayProductionHost
	case Integration:
		return webpayIntegrationHost
	default:
		return webpayIntegrationHost
	}
}
