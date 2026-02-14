package webpayplus

// CreateResponse represents the response from creating a transaction.
type CreateResponse struct {
	Token string `json:"token"`
	URL   string `json:"url"`
}

// CardDetail contains information about the card used in the transaction.
type CardDetail struct {
	CardNumber string `json:"card_number"`
}

// CommitResponse represents the response from committing a transaction.
type CommitResponse struct {
	Vci                string     `json:"vci"`
	Amount             float64    `json:"amount"`
	Status             string     `json:"status"`
	BuyOrder           string     `json:"buy_order"`
	SessionID          string     `json:"session_id"`
	CardDetail         CardDetail `json:"card_detail"`
	AccountingDate     string     `json:"accounting_date"`
	TransactionDate    string     `json:"transaction_date"`
	AuthorizationCode  string     `json:"authorization_code"`
	PaymentTypeCode    string     `json:"payment_type_code"`
	ResponseCode       int        `json:"response_code"`
	InstallmentsAmount float64    `json:"installments_amount"`
	InstallmentsNumber int        `json:"installments_number"`
	Balance            float64    `json:"balance"`
}

// StatusResponse represents the response from getting a transaction status.
// It has the same structure as CommitResponse.
type StatusResponse = CommitResponse

// RefundResponse represents the response from refunding a transaction.
type RefundResponse struct {
	Type              string  `json:"type"`
	AuthorizationCode string  `json:"authorization_code"`
	AuthorizationDate string  `json:"authorization_date"`
	NullifiedAmount   float64 `json:"nullified_amount"`
	Balance           float64 `json:"balance"`
	ResponseCode      int     `json:"response_code"`
}
