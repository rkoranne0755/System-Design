// File: design-patterns/solid/ocp/before.go
// Topic: OCP (BEFORE) – Switch/if anti-pattern
// Run:   go run before.go
//
// Problem:
// - Adding a new payment method (e.g., ApplePay, Crypto) forces edits here.
// - This grows a fragile switch/if ladder and violates OCP.

package main

import (
	"errors"
	"fmt"
	"strings"
)

func calculateTotalBefore(method string, amount float64) (float64, error) {
	if amount <= 0 {
		return 0, errors.New("amount must be positive")
	}

	var fee float64
	switch strings.ToLower(method) {
	case "credit_card":
		if amount < 1 {
			return 0, errors.New("credit card minimum is 1 unit")
		}
		fee = amount * 0.018 // 1.8% fee
	case "upi":
		if amount > 10000 {
			fee = 15 // flat fee beyond threshold
		} else {
			fee = 0
		}
	case "paypal":
		fee = 0.025*amount + 3 // 2.5% + fixed 3
	default:
		return 0, fmt.Errorf("unsupported payment method: %s", method)
	}

	total := amount + fee
	fmt.Printf("[BEFORE] Executed %s payment of %.2f (fee: %.2f, total: %.2f)\n",
		method, amount, fee, total)
	return total, nil
}

func before() {
	_, _ = calculateTotalBefore("credit_card", 120)
	_, _ = calculateTotalBefore("upi", 20000)
	_, _ = calculateTotalBefore("paypal", 50)

	// Adding a NEW method (e.g., "applepay") requires editing this file:
	if _, err := calculateTotalBefore("applepay", 800); err != nil {
		fmt.Println("[BEFORE]", err)
	}
}
