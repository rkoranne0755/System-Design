// File: design-patterns/solid/ocp/after.go
// Topic: OCP (AFTER) – Interface + Registry (extensible)
// Run:   go run after.go
//
// Design:
// - Add NEW behavior by ADDING new types that satisfy interfaces.
// - Core checkout stays CLOSED to modification.
//
// What’s here:
//   1) PaymentMethod interface (Validate, Fee, Execute, Name).
//   2) A registry to resolve methods from strings/config.
//   3) DiscountPolicy interface (open extension axis).
//   4) Concrete methods: CreditCard, UPI, PayPal, ApplePay (added later).
//   5) checkoutAfter() depends only on abstractions.

package main

import (
	"errors"
	"fmt"
	"strings"
)

// ---------- Extension Point: PaymentMethod ----------

type PaymentMethod interface {
	Name() string
	Validate(amount float64) error
	Fee(amount float64) float64
	Execute(amount float64) error
}

type PaymentFactory func() PaymentMethod

var paymentRegistry = map[string]PaymentFactory{}

func RegisterPaymentMethod(key string, factory PaymentFactory) {
	paymentRegistry[strings.ToLower(key)] = factory
}

func resolvePayment(key string) (PaymentMethod, error) {
	f, ok := paymentRegistry[strings.ToLower(key)]
	if !ok {
		return nil, fmt.Errorf("no payment method registered for key: %s", key)
	}
	return f(), nil
}

// ---------- Concrete Payment Methods (easy to add more) ----------

type CreditCard struct{}

func (c CreditCard) Name() string { return "credit_card" }
func (c CreditCard) Validate(amount float64) error {
	if amount < 1 {
		return errors.New("credit card minimum is 1 unit")
	}
	return nil
}
func (c CreditCard) Fee(amount float64) float64 { return amount * 0.018 }
func (c CreditCard) Execute(amount float64) error {
	fmt.Printf("[AFTER ] Executing %s charge of %.2f\n", c.Name(), amount)
	return nil
}

type UPI struct{}

func (u UPI) Name() string { return "upi" }
func (u UPI) Validate(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}
	return nil
}
func (u UPI) Fee(amount float64) float64 {
	if amount > 10000 {
		return 15
	}
	return 0
}
func (u UPI) Execute(amount float64) error {
	fmt.Printf("[AFTER ] Executing %s transfer of %.2f\n", u.Name(), amount)
	return nil
}

type PayPal struct{}

func (p PayPal) Name() string { return "paypal" }
func (p PayPal) Validate(amount float64) error {
	if amount < 0.5 {
		return errors.New("paypal minimum is 0.5 unit")
	}
	return nil
}
func (p PayPal) Fee(amount float64) float64 { return 0.025*amount + 3 }
func (p PayPal) Execute(amount float64) error {
	fmt.Printf("[AFTER ] Executing %s payment of %.2f\n", p.Name(), amount)
	return nil
}

// 🚀 New method added later — without touching checkoutAfter():
type ApplePay struct{}

func (a ApplePay) Name() string { return "applepay" }
func (a ApplePay) Validate(amount float64) error {
	if amount < 2 {
		return errors.New("apple pay requires minimum 2 units")
	}
	return nil
}
func (a ApplePay) Fee(amount float64) float64 {
	if amount > 500 {
		return amount * 0.015 // 1.5% for larger baskets
	}
	return amount * 0.019 // 1.9% small baskets
}
func (a ApplePay) Execute(amount float64) error {
	fmt.Printf("[AFTER ] Executing %s payment of %.2f (tokenized)\n", a.Name(), amount)
	return nil
}

// ---------- Extension Point: DiscountPolicy (orthogonal, composable) ----------

type DiscountPolicy interface {
	Apply(subtotal float64) float64
}

type NoDiscount struct{}

func (d NoDiscount) Apply(subtotal float64) float64 { return subtotal }

type PercentageOff struct{ Pct float64 }               // e.g., 10% off
func (d PercentageOff) Apply(subtotal float64) float64 { return subtotal * (1 - d.Pct) }

type FixedOff struct{ Amount float64 } // e.g., 5 units off
func (d FixedOff) Apply(subtotal float64) float64 {
	x := subtotal - d.Amount
	if x < 0 {
		return 0
	}
	return x
}

type ChainDiscount struct{ Policies []DiscountPolicy }

func (c ChainDiscount) Apply(subtotal float64) float64 {
	out := subtotal
	for _, p := range c.Policies {
		out = p.Apply(out)
	}
	return out
}

// ---------- Core checkout (closed to modification) ----------

func checkoutAfter(methodKey string, amount float64, discount DiscountPolicy) (float64, error) {
	pm, err := resolvePayment(methodKey)
	if err != nil {
		return 0, err
	}
	if err := pm.Validate(amount); err != nil {
		return 0, err
	}

	fee := pm.Fee(amount)
	subtotal := amount + fee

	if discount == nil {
		discount = NoDiscount{}
	}
	total := discount.Apply(subtotal)

	if err := pm.Execute(total); err != nil {
		return 0, err
	}

	fmt.Printf("[AFTER ] %s | amount: %.2f, fee: %.2f, total(after discounts): %.2f\n",
		pm.Name(), amount, fee, total)
	return total, nil
}

// ---------- Wiring & Demo ----------

func init() {
	RegisterPaymentMethod("credit_card", func() PaymentMethod { return CreditCard{} })
	RegisterPaymentMethod("upi", func() PaymentMethod { return UPI{} })
	RegisterPaymentMethod("paypal", func() PaymentMethod { return PayPal{} })
	// Added later (no core changes)
	RegisterPaymentMethod("applepay", func() PaymentMethod { return ApplePay{} })
}

func after() {
	// No discount
	_, _ = checkoutAfter("credit_card", 120, nil)

	// 10% seasonal + fixed 5 off (composed)
	discount := ChainDiscount{Policies: []DiscountPolicy{
		PercentageOff{Pct: 0.10},
		FixedOff{Amount: 5},
	}}
	_, _ = checkoutAfter("paypal", 50, discount)

	// New method (ApplePay) works without editing checkout:
	_, _ = checkoutAfter("applepay", 800, PercentageOff{Pct: 0.05})

	// UPI small ticket
	_, _ = checkoutAfter("upi", 300, nil)
}
