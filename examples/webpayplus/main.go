// Example usage of the Transbank SDK for Webpay Plus.
//
// This example demonstrates how to create a transaction using the integration environment.
// In a real application, you would:
// 1. Create a transaction and get the token/URL
// 2. Redirect the user to the URL with the token
// 3. After the user completes payment, they are redirected back to your return_url
// 4. Commit the transaction using the token
// 5. Optionally check status or process refunds
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jestays/transbank-sdk-go/common"
	"github.com/jestays/transbank-sdk-go/webpay/webpayplus"
)

func main() {
	ctx := context.Background()

	// Example 1: Using the builder pattern (recommended)
	// This creates a transaction client for the integration/test environment
	tx := webpayplus.TransactionBuilder.BuildForIntegration(
		webpayplus.DefaultCommerceCode,
		webpayplus.DefaultAPIKey,
	)

	// Example 2: Using custom options
	// Useful when you need to customize timeout or other settings
	/*
		opts := common.NewWebpayOptions(
			"597055555532",
			"579B532A7440BB0C9079DED94D31EA1615BACEB56610332264630D42D0A36B1C",
			common.Integration,
		).WithTimeout(60 * time.Second)

		tx := webpayplus.NewTransaction(opts)
	*/

	// Example 3: For production environment
	/*
		tx := webpayplus.TransactionBuilder.BuildForProduction(
			"your_commerce_code",
			"your_api_key",
		)
	*/

	// Create a new transaction
	buyOrder := fmt.Sprintf("order-%d", time.Now().Unix())
	sessionID := fmt.Sprintf("session-%d", time.Now().Unix())
	amount := 10000.0
	returnURL := "https://your-site.com/webpay/return"

	fmt.Println("Creating transaction...")
	fmt.Printf("  Buy Order: %s\n", buyOrder)
	fmt.Printf("  Session ID: %s\n", sessionID)
	fmt.Printf("  Amount: %.2f\n", amount)
	fmt.Printf("  Return URL: %s\n", returnURL)

	createResp, err := tx.Create(ctx, buyOrder, sessionID, amount, returnURL)
	if err != nil {
		// Handle specific error types
		var createErr *common.TransactionCreateError
		if errors.As(err, &createErr) {
			log.Fatalf("Transaction create error (status %d): %s",
				createErr.StatusCode, createErr.Message)
		}
		log.Fatalf("Unexpected error: %v", err)
	}

	fmt.Println("\nTransaction created successfully!")
	fmt.Printf("  Token: %s\n", createResp.Token)
	fmt.Printf("  URL: %s\n", createResp.URL)
	fmt.Printf("\nRedirect user to: %s?token_ws=%s\n", createResp.URL, createResp.Token)

	// In a real application, you would redirect the user to the URL above.
	// After the user completes the payment, Transbank redirects them to your return_url.
	// Then you would commit the transaction:

	/*
		// Commit the transaction
		fmt.Println("\nCommitting transaction...")
		commitResp, err := tx.Commit(ctx, createResp.Token)
		if err != nil {
			var commitErr *common.TransactionCommitError
			if errors.As(err, &commitErr) {
				log.Fatalf("Transaction commit error (status %d): %s",
					commitErr.StatusCode, commitErr.Message)
			}
			log.Fatalf("Unexpected error: %v", err)
		}

		fmt.Println("\nTransaction committed successfully!")
		fmt.Printf("  Status: %s\n", commitResp.Status)
		fmt.Printf("  Amount: %.2f\n", commitResp.Amount)
		fmt.Printf("  Authorization Code: %s\n", commitResp.AuthorizationCode)
		fmt.Printf("  Card Number: %s\n", commitResp.CardDetail.CardNumber)
		fmt.Printf("  Response Code: %d\n", commitResp.ResponseCode)

		// Check transaction status
		fmt.Println("\nGetting transaction status...")
		statusResp, err := tx.Status(ctx, createResp.Token)
		if err != nil {
			log.Fatalf("Error getting status: %v", err)
		}
		fmt.Printf("  Current Status: %s\n", statusResp.Status)

		// Refund example (only for completed transactions)
		fmt.Println("\nRefunding transaction...")
		refundResp, err := tx.Refund(ctx, createResp.Token, 5000)
		if err != nil {
			log.Fatalf("Error refunding: %v", err)
		}
		fmt.Printf("  Refund Type: %s\n", refundResp.Type)
		fmt.Printf("  Nullified Amount: %.2f\n", refundResp.NullifiedAmount)
		fmt.Printf("  Balance: %.2f\n", refundResp.Balance)
	*/
}
