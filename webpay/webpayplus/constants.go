// Package webpayplus provides the Webpay Plus transaction functionality.
package webpayplus

const (
	// DefaultCommerceCode is the test commerce code provided by Transbank.
	DefaultCommerceCode = "597055555532"

	// DefaultAPIKey is the test API key provided by Transbank.
	DefaultAPIKey = "579B532A7440BB0C9079DED94D31EA1615BACEB56610332264630D42D0A36B1C"
)

// API endpoints for Webpay Plus transactions.
const (
	createEndpoint = "/rswebpaytransaction/api/webpay/v1.2/transactions"
	commitEndpoint = "/rswebpaytransaction/api/webpay/v1.2/transactions/%s"
	statusEndpoint = "/rswebpaytransaction/api/webpay/v1.2/transactions/%s"
	refundEndpoint = "/rswebpaytransaction/api/webpay/v1.2/transactions/%s/refunds"
)
