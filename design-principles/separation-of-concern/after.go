c// File: design-patterns/principles/soc/after.go
// Topic: Separation of Concerns (AFTER) — layered, swappable parts
// Run via main.go
//
// Fix:
// - Split the flow into clear concerns:
//   1) ValidatorAfter           (input validation)
//   2) PricingServiceAfter      (business rules)
//   3) OrderRepoAfter           (persistence abstraction)
//   4) MailerAfter              (notification abstraction)
//   5) ControllerAfter          (orchestrates the use case)
// - Each part has one job; wiring is explicit; easy to unit test.

package main

import (
	"errors"
	"fmt"
	"strings"
)

// ---------- Models ----------
type LineItemAfter struct {
	SKU       string
	Qty       int
	UnitPrice float64
}

type CheckoutInputAfter struct {
	UserEmail string
	Items     []LineItemAfter
	Coupon    string
}

type OrderAfter struct {
	ID        string
	UserEmail string
	Subtotal  float64
	Discount  float64
	Total     float64
}

// ---------- 1) Validation ----------
type ValidatorAfter struct{}

func (ValidatorAfter) ValidateCheckoutAfter(in CheckoutInputAfter) error {
	if !strings.Contains(in.UserEmail, "@") {
		return errors.New("invalid email")
	}
	if len(in.Items) == 0 {
		return errors.New("no items")
	}
	for _, it := range in.Items {
		if it.Qty <= 0 || it.UnitPrice <= 0 {
			return errors.New("bad item line")
		}
	}
	return nil
}

// ---------- 2) Pricing (business rules) ----------
type PricingServiceAfter struct{}

func (PricingServiceAfter) PriceAfter(items []LineItemAfter, coupon string) (subtotal, discount, total float64) {
	for _, it := range items {
		subtotal += float64(it.Qty) * it.UnitPrice
	}
	if strings.EqualFold(coupon, "FLAT50") && subtotal >= 500 {
		discount = 50
	}
	total = subtotal - discount
	return
}

// ---------- 3) Persistence abstraction ----------
type OrderRepoAfter interface {
	SaveAfter(o OrderAfter) error
	NextIDAfter() string
}

// In-memory repo (could swap with Postgres/Mongo later)
type InMemoryOrderRepoAfter struct {
	data map[string]OrderAfter
	next int
}

func NewInMemoryOrderRepoAfter() *InMemoryOrderRepoAfter {
	return &InMemoryOrderRepoAfter{data: map[string]OrderAfter{}, next: 1}
}
func (r *InMemoryOrderRepoAfter) SaveAfter(o OrderAfter) error {
	r.data[o.ID] = o
	return nil
}
func (r *InMemoryOrderRepoAfter) NextIDAfter() string {
	id := fmt.Sprintf("ORD-%d", r.next)
	r.next++
	return id
}

// ---------- 4) Mailer abstraction ----------
type MailerAfter interface {
	SendAfter(to, subject, body string) error
}

type ConsoleMailerAfter struct{}

func (ConsoleMailerAfter) SendAfter(to, subject, body string) error {
	fmt.Printf("[EMAIL-AFTER] to=%s subject=%q body=%q\n", to, subject, body)
	return nil
}

// ---------- 5) Controller (orchestration) ----------
type ControllerAfter struct {
	Validator ValidatorAfter
	Pricing   PricingServiceAfter
	Repo      OrderRepoAfter
	Mailer    MailerAfter
}

func (c ControllerAfter) HandleCheckoutAfter(in CheckoutInputAfter) (string, error) {
	if err := c.Validator.ValidateCheckoutAfter(in); err != nil {
		return "", err
	}
	sub, disc, total := c.Pricing.PriceAfter(in.Items, in.Coupon)
	o := OrderAfter{
		ID:        c.Repo.NextIDAfter(),
		UserEmail: in.UserEmail,
		Subtotal:  sub,
		Discount:  disc,
		Total:     total,
	}
	if err := c.Repo.SaveAfter(o); err != nil {
		return "", err
	}
	_ = c.Mailer.SendAfter(in.UserEmail, "Order Confirmation",
		fmt.Sprintf("Order %s total=%.2f", o.ID, o.Total))

	// Presentation/response stays here (controller/UI concern)
	fmt.Printf("[HTTP-AFTER] 201 Created {id:%s,total:%.2f}\n", o.ID, o.Total)
	return o.ID, nil
}

func after() {
	fmt.Println("== SoC AFTER ==")
	ctrl := ControllerAfter{
		Validator: ValidatorAfter{},
		Pricing:   PricingServiceAfter{},
		Repo:      NewInMemoryOrderRepoAfter(),
		Mailer:    ConsoleMailerAfter{},
	}
	_, _ = ctrl.HandleCheckoutAfter(CheckoutInputAfter{
		UserEmail: "alice@example.com",
		Coupon:    "FLAT50",
		Items: []LineItemAfter{
			{SKU: "A", Qty: 2, UnitPrice: 300},
			{SKU: "B", Qty: 1, UnitPrice: 200},
		},
	})
}
