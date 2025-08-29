// File: design-patterns/solid/dry/after.go
// Topic: DRY (AFTER) — Centralize business rules in a single engine
// Run via main.go
//
// Fix:
// - Extract shared rules into a PricingEngineAfter with small, testable steps.
// - Both Checkout and Quote call the same engine (single source of truth).
// - Future changes (e.g., new cap, different tax rate) done in one place.
// - Adds extra educational detail: separates discount/shipping calculation helpers.
package main

import (
	"fmt"
	"strings"
)

type CartItemAfter struct {
	SKU       string
	Qty       int
	UnitPrice float64
}

type CartAfter struct {
	UserTier string
	City     string
	Items    []CartItemAfter
	Coupon   string
}

// PricingEngineAfter centralizes business rules (single source of truth).
type PricingEngineAfter struct {
	TaxRate float64 // e.g., 0.18
}

type TotalsAfter struct {
	Subtotal float64
	Discount float64
	Shipping float64
	Tax      float64
	Total    float64
}

func (e PricingEngineAfter) ComputeTotalsAfter(cart CartAfter) TotalsAfter {
	sub := e.subtotalAfter(cart)
	disc := e.discountAfter(sub, cart.UserTier, cart.Coupon)
	ship := e.shippingAfter(sub, disc, cart.City)
	taxBase := (sub - disc) + ship
	tax := round2(taxBase * e.TaxRate)
	total := round2(taxBase + tax)
	return TotalsAfter{
		Subtotal: sub,
		Discount: disc,
		Shipping: ship,
		Tax:      tax,
		Total:    total,
	}
}

// --- Extracted helpers (each does one thing well) ---

func (e PricingEngineAfter) subtotalAfter(cart CartAfter) float64 {
	var sum float64
	for _, it := range cart.Items {
		sum += float64(it.Qty) * it.UnitPrice
	}
	return sum
}

func (e PricingEngineAfter) discountAfter(subtotal float64, tier, coupon string) float64 {
	var d float64
	switch strings.ToLower(tier) {
	case "gold":
		d += subtotal * 0.05
	case "platinum":
		d += subtotal * 0.10
	}
	if strings.EqualFold(coupon, "FLAT50") && subtotal >= 500 {
		d += 50
	}
	// cap at 30% to protect margins
	max := subtotal * 0.30
	if d > max {
		d = max
	}
	return d
}

func (e PricingEngineAfter) shippingAfter(subtotal, discount float64, city string) float64 {
	if subtotal-discount >= 1000 {
		return 0
	}
	if strings.EqualFold(city, "mumbai") || strings.EqualFold(city, "delhi") {
		return 49
	}
	return 79
}

// CheckoutHandlerAfter reuses PricingEngineAfter (no duplication)
type CheckoutHandlerAfter struct {
	Engine PricingEngineAfter
}

func (h CheckoutHandlerAfter) PlaceOrderAfter(cart CartAfter) {
	t := h.Engine.ComputeTotalsAfter(cart)
	fmt.Printf("[AFTER][Checkout] sub=%.2f disc=%.2f ship=%.2f tax=%.2f total=%.2f\n",
		t.Subtotal, t.Discount, t.Shipping, t.Tax, t.Total)
}

// QuoteServiceAfter reuses the same engine (still no duplication)
type QuoteServiceAfter struct {
	Engine PricingEngineAfter
}

func (s QuoteServiceAfter) GetQuoteAfter(cart CartAfter) {
	t := s.Engine.ComputeTotalsAfter(cart)
	fmt.Printf("[AFTER][Quote]    sub=%.2f disc=%.2f ship=%.2f tax=%.2f total=%.2f\n",
		t.Subtotal, t.Discount, t.Shipping, t.Tax, t.Total)
}

func after() {
	fmt.Println("== DRY AFTER ==")
	engine := PricingEngineAfter{TaxRate: 0.18}
	cart := CartAfter{
		UserTier: "gold",
		City:     "Mumbai",
		Coupon:   "FLAT50",
		Items: []CartItemAfter{
			{SKU: "A1", Qty: 2, UnitPrice: 300},
			{SKU: "B2", Qty: 1, UnitPrice: 500},
		},
	}
	CheckoutHandlerAfter{Engine: engine}.PlaceOrderAfter(cart)
	QuoteServiceAfter{Engine: engine}.GetQuoteAfter(cart)
}
