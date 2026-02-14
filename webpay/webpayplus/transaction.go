package webpayplus

import (
	"context"
	"fmt"

	"github.com/jestays/transbank-sdk-go/common"
)

// Transaction provides methods to interact with Webpay Plus transactions.
type Transaction struct {
	options        *common.WebpayOptions
	requestService *common.RequestService
}

// TransactionBuilder is a helper type to provide class-method-like builders.
// Usage: webpayplus.Transaction.BuildForIntegration(commerceCode, apiKey)
var TransactionBuilder transactionBuilderType

type transactionBuilderType struct{}

// BuildForIntegration creates a new Transaction configured for the integration/test environment.
func (transactionBuilderType) BuildForIntegration(commerceCode, apiKey string) *Transaction {
	opts := common.NewWebpayOptions(commerceCode, apiKey, common.Integration)
	return NewTransaction(opts)
}

// BuildForProduction creates a new Transaction configured for the production environment.
func (transactionBuilderType) BuildForProduction(commerceCode, apiKey string) *Transaction {
	opts := common.NewWebpayOptions(commerceCode, apiKey, common.Production)
	return NewTransaction(opts)
}

// NewTransaction creates a new Transaction with the given options.
func NewTransaction(options *common.WebpayOptions) *Transaction {
	return &Transaction{
		options:        options,
		requestService: common.NewRequestService(options),
	}
}

// Create initiates a new Webpay Plus transaction.
//
// Parameters:
//   - ctx: Context for the request
//   - buyOrder: Unique identifier for the purchase order (max 26 characters)
//   - sessionID: Session identifier (max 61 characters)
//   - amount: Transaction amount
//   - returnURL: URL to redirect after payment (max 256 characters)
//
// Returns the transaction token and URL to redirect the user.
func (t *Transaction) Create(ctx context.Context, buyOrder, sessionID string, amount float64, returnURL string) (*CreateResponse, error) {
	// Validate parameters
	if err := common.HasTextWithMaxLength(buyOrder, common.BuyOrderMaxLength, "buy_order"); err != nil {
		return nil, common.NewTransactionCreateError(err.Error(), 0, 0)
	}
	if err := common.HasTextWithMaxLength(sessionID, common.SessionIDMaxLength, "session_id"); err != nil {
		return nil, common.NewTransactionCreateError(err.Error(), 0, 0)
	}
	if err := common.HasTextWithMaxLength(returnURL, common.ReturnURLMaxLength, "return_url"); err != nil {
		return nil, common.NewTransactionCreateError(err.Error(), 0, 0)
	}
	if err := common.HasPositiveAmount(amount, "amount"); err != nil {
		return nil, common.NewTransactionCreateError(err.Error(), 0, 0)
	}

	req := &createRequest{
		BuyOrder:  buyOrder,
		SessionID: sessionID,
		Amount:    amount,
		ReturnURL: returnURL,
	}

	var response CreateResponse
	if err := t.requestService.Post(ctx, createEndpoint, req, &response); err != nil {
		if tbkErr, ok := err.(*common.TransbankError); ok {
			return nil, common.NewTransactionCreateError(tbkErr.Message, tbkErr.Code, tbkErr.StatusCode)
		}
		return nil, common.NewTransactionCreateError(err.Error(), 0, 0)
	}

	return &response, nil
}

// Commit confirms a transaction after the user has completed the payment flow.
//
// Parameters:
//   - ctx: Context for the request
//   - token: Transaction token received from Create
//
// Returns the transaction details including status and authorization code.
func (t *Transaction) Commit(ctx context.Context, token string) (*CommitResponse, error) {
	if err := common.HasTextWithMaxLength(token, common.TokenMaxLength, "token"); err != nil {
		return nil, common.NewTransactionCommitError(err.Error(), 0, 0)
	}

	endpoint := fmt.Sprintf(commitEndpoint, token)

	var response CommitResponse
	if err := t.requestService.Put(ctx, endpoint, nil, &response); err != nil {
		if tbkErr, ok := err.(*common.TransbankError); ok {
			return nil, common.NewTransactionCommitError(tbkErr.Message, tbkErr.Code, tbkErr.StatusCode)
		}
		return nil, common.NewTransactionCommitError(err.Error(), 0, 0)
	}

	return &response, nil
}

// Status retrieves the current status of a transaction.
//
// Parameters:
//   - ctx: Context for the request
//   - token: Transaction token received from Create
//
// Returns the transaction details including current status.
func (t *Transaction) Status(ctx context.Context, token string) (*StatusResponse, error) {
	if err := common.HasTextWithMaxLength(token, common.TokenMaxLength, "token"); err != nil {
		return nil, common.NewTransactionStatusError(err.Error(), 0, 0)
	}

	endpoint := fmt.Sprintf(statusEndpoint, token)

	var response StatusResponse
	if err := t.requestService.Get(ctx, endpoint, &response); err != nil {
		if tbkErr, ok := err.(*common.TransbankError); ok {
			return nil, common.NewTransactionStatusError(tbkErr.Message, tbkErr.Code, tbkErr.StatusCode)
		}
		return nil, common.NewTransactionStatusError(err.Error(), 0, 0)
	}

	return &response, nil
}

// Refund requests a refund for a completed transaction.
//
// Parameters:
//   - ctx: Context for the request
//   - token: Transaction token received from Create
//   - amount: Amount to refund
//
// Returns the refund details including authorization code.
func (t *Transaction) Refund(ctx context.Context, token string, amount float64) (*RefundResponse, error) {
	if err := common.HasTextWithMaxLength(token, common.TokenMaxLength, "token"); err != nil {
		return nil, common.NewTransactionRefundError(err.Error(), 0, 0)
	}
	if err := common.HasPositiveAmount(amount, "amount"); err != nil {
		return nil, common.NewTransactionRefundError(err.Error(), 0, 0)
	}

	endpoint := fmt.Sprintf(refundEndpoint, token)
	req := &refundRequest{Amount: amount}

	var response RefundResponse
	if err := t.requestService.Post(ctx, endpoint, req, &response); err != nil {
		if tbkErr, ok := err.(*common.TransbankError); ok {
			return nil, common.NewTransactionRefundError(tbkErr.Message, tbkErr.Code, tbkErr.StatusCode)
		}
		return nil, common.NewTransactionRefundError(err.Error(), 0, 0)
	}

	return &response, nil
}
