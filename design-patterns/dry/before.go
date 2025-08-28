// File: design-patterns/solid/dry/before.go
// Topic: DRY (BEFORE) — Duplicated business rules across services
// Run via main.go
//
// Scenario:
// - Two places compute order totals: CheckoutHandlerBefore and QuoteServiceBefore.
// - Both duplicate discount, tax, and shipping rules → drift & bugs over time.
// - Any change in business logic must be applied in multiple places (risky).
package main

import (
	"fmt"
	"strings"
)

type CartItemBefore struct {
	SKU       string
	Qty       int
	UnitPrice float64
}

type CartBefore struct {
	UserTier string // "regular" | "gold" | "platinum"
	City     string // shipping zone proxy
	Items    []CartItemBefore
	Coupon   string // e.g., "FLAT50" or "NONE"
}

// --- Duplicated rule blocks (anti-DRY) ---

// computeTotalsCheckoutBefore duplicates business rules inline
func computeTotalsCheckoutBefore(cart CartBefore) (subtotal, discount, shipping, tax, total float64) {
	// subtotal
	for _, it := range cart.Items {
		subtotal += float64(it.Qty) * it.UnitPrice
	}

	// discount: tier + coupon
	switch strings.ToLower(cart.UserTier) {
	case "gold":
		discount += subtotal * 0.05
	case "platinum":
		discount += subtotal * 0.10
	}
	if strings.EqualFold(cart.Coupon, "FLAT50") && subtotal >= 500 {
		discount += 50
	}
	if discount > subtotal*0.30 {
		discount = subtotal * 0.30 // cap 30%
	}

	// shipping rule
	if subtotal-discount >= 1000 {
		shipping = 0
	} else {
		if strings.EqualFold(cart.City, "mumbai") || strings.EqualFold(cart.City, "delhi") {
			shipping = 49
		} else {
			shipping = 79
		}
	}

	// tax 18% on (subtotal - discount + shipping)
	taxBase := (subtotal - discount) + shipping
	tax = round2(taxBase * 0.18)

	total = round2(taxBase + tax)
	return
}

// computeTotalsQuoteBefore — SAME logic copy-pasted (anti-DRY)
func computeTotalsQuoteBefore(cart CartBefore) (subtotal, discount, shipping, tax, total float64) {
	for _, it := range cart.Items {
		subtotal += float64(it.Qty) * it.UnitPrice
	}
	switch strings.ToLower(cart.UserTier) {
	case "gold":
		discount += subtotal * 0.05
	case "platinum":
		discount += subtotal * 0.10
	}
	if strings.EqualFold(cart.Coupon, "FLAT50") && subtotal >= 500 {
		discount += 50
	}
	if discount > subtotal*0.30 {
		discount = subtotal * 0.30
	}
	if subtotal-discount >= 1000 {
		shipping = 0
	} else {
		if strings.EqualFold(cart.City, "mumbai") || strings.EqualFold(cart.City, "delhi") {
			shipping = 49
		} else {
			shipping = 79
		}
	}
	taxBase := (subtotal - discount) + shipping
	tax = round2(taxBase * 0.18)
	total = round2(taxBase + tax)
	return
}

// CheckoutHandlerBefore uses its own duplicated calc
type CheckoutHandlerBefore struct{}

func (h CheckoutHandlerBefore) PlaceOrderBefore(cart CartBefore) {
	sub, disc, ship, tax, total := computeTotalsCheckoutBefore(cart)
	fmt.Printf("[BEFORE][Checkout] sub=%.2f disc=%.2f ship=%.2f tax=%.2f total=%.2f\n",
		sub, disc, ship, tax, total)
}

// QuoteServiceBefore uses another duplicated calc
type QuoteServiceBefore struct{}

func (s QuoteServiceBefore) GetQuoteBefore(cart CartBefore) {
	sub, disc, ship, tax, total := computeTotalsQuoteBefore(cart)
	fmt.Printf("[BEFORE][Quote]    sub=%.2f disc=%.2f ship=%.2f tax=%.2f total=%.2f\n",
		sub, disc, ship, tax, total)
}

func before() {
	fmt.Println("== DRY BEFORE ==")
	cart := CartBefore{
		UserTier: "gold",
		City:     "Mumbai",
		Coupon:   "FLAT50",
		Items: []CartItemBefore{
			{SKU: "A1", Qty: 2, UnitPrice: 300},
			{SKU: "B2", Qty: 1, UnitPrice: 500},
		},
	}
	CheckoutHandlerBefore{}.PlaceOrderBefore(cart)
	QuoteServiceBefore{}.GetQuoteBefore(cart)
}

// small helper
func round2(x float64) float64 {
	return float64(int(x*100+0.5)) / 100
}
