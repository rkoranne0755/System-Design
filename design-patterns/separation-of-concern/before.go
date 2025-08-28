// File: design-patterns/principles/soc/before.go
// Topic: Separation of Concerns (BEFORE) — everything tangled
// Run via main.go
//
// Scenario:
// - We expose an "order checkout" action.
// - BEFORE: One function handles HTTP-ish input parsing, validation, pricing,
//   persistence, and email notifications — all in one place.
// - Problems:
//   * Hard to test (no seams).
//   * Changing DB/email/pricing touches this function.
//   * No clear boundaries between concerns.

package main

import (
	"errors"
	"fmt"
	"strings"
)

// pretend HTTP input
type CheckoutInputBefore struct {
	UserEmail string
	Items     []LineItemBefore
	Coupon    string
}

type LineItemBefore struct {
	SKU       string
	Qty       int
	UnitPrice float64
}

// Global "DB"
var ordersTableBefore = map[string]OrderRowBefore{}
var nextIDBefore = 1

type OrderRowBefore struct {
	ID        string
	UserEmail string
	Subtotal  float64
	Discount  float64
	Total     float64
}

// Mixed-all-together controller
func HandleCheckoutBefore(in CheckoutInputBefore) (string, error) {
	// validation (concern #1)
	if !strings.Contains(in.UserEmail, "@") {
		return "", errors.New("invalid email")
	}
	if len(in.Items) == 0 {
		return "", errors.New("no items")
	}
	for _, it := range in.Items {
		if it.Qty <= 0 || it.UnitPrice <= 0 {
			return "", errors.New("bad item line")
		}
	}

	// pricing (concern #2)
	var subtotal float64
	for _, it := range in.Items {
		subtotal += float64(it.Qty) * it.UnitPrice
	}
	var discount float64
	if strings.EqualFold(in.Coupon, "FLAT50") && subtotal >= 500 {
		discount = 50
	}
	total := subtotal - discount

	// persistence (concern #3)
	id := fmt.Sprintf("ORD-%d", nextIDBefore)
	nextIDBefore++
	ordersTableBefore[id] = OrderRowBefore{
		ID:        id,
		UserEmail: in.UserEmail,
		Subtotal:  subtotal,
		Discount:  discount,
		Total:     total,
	}

	// email (concern #4)
	fmt.Printf("[EMAIL-BEFORE] to=%s subject=%q body=%q\n",
		in.UserEmail, "Order Confirmation", fmt.Sprintf("Order %s total=%.2f", id, total))

	// presentation/response (concern #5)
	fmt.Printf("[HTTP-BEFORE] 201 Created {id:%s,total:%.2f}\n", id, total)
	return id, nil
}

func before() {
	fmt.Println("== SoC BEFORE ==")
	_, _ = HandleCheckoutBefore(CheckoutInputBefore{
		UserEmail: "alice@example.com",
		Coupon:    "FLAT50",
		Items: []LineItemBefore{
			{SKU: "A", Qty: 2, UnitPrice: 300},
			{SKU: "B", Qty: 1, UnitPrice: 200},
		},
	})
}
