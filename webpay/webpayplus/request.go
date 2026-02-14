package webpayplus

// createRequest represents the request body for creating a transaction.
type createRequest struct {
	BuyOrder  string  `json:"buy_order"`
	SessionID string  `json:"session_id"`
	Amount    float64 `json:"amount"`
	ReturnURL string  `json:"return_url"`
}

// refundRequest represents the request body for refunding a transaction.
type refundRequest struct {
	Amount float64 `json:"amount"`
}
