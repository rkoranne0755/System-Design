// File: design-patterns/solid/dip/before.go
// Topic: DIP (BEFORE) — High-level module depends on low-level concrete details
// Run:   go run main.go (in this folder)
//
// Problem:
// - OrderServiceBefore directly constructs and depends on concrete MySQLClientBefore and SMTPSenderBefore.
// - Changing DB (MySQL→Postgres) or mailer requires editing OrderServiceBefore (tight coupling).
// - Hard to unit-test OrderServiceBefore because dependencies aren’t swappable.

package main

import (
	"errors"
	"fmt"
)

// ----- Low-level concretes (DB, Mailer) -----

type MySQLClientBefore struct{}

func (db MySQLClientBefore) ConnectBefore() error {
	fmt.Println("[MySQLBefore] connect")
	return nil
}
func (db MySQLClientBefore) SaveOrderBefore(orderID string, amount float64) error {
	fmt.Printf("[MySQLBefore] save order id=%s amount=%.2f\n", orderID, amount)
	return nil
}

type SMTPSenderBefore struct{}

func (s SMTPSenderBefore) SendBefore(to, subject, body string) error {
	if to == "" {
		return errors.New("smtpBefore: missing recipient")
	}
	fmt.Printf("[SMTPBefore] to=%s subject=%q body(len)=%d\n", to, subject, len(body))
	return nil
}

// ----- High-level module (tightly coupled to concretes) -----

type OrderServiceBefore struct {
	db    MySQLClientBefore // concrete
	mail  SMTPSenderBefore  // concrete
	admin string
}

func NewOrderServiceBefore(adminEmail string) (*OrderServiceBefore, error) {
	svc := &OrderServiceBefore{
		db:    MySQLClientBefore{},
		mail:  SMTPSenderBefore{},
		admin: adminEmail,
	}
	if err := svc.db.ConnectBefore(); err != nil {
		return nil, err
	}
	return svc, nil
}

func (s *OrderServiceBefore) PlaceOrderBefore(id string, amount float64, userEmail string) error {
	if err := s.db.SaveOrderBefore(id, amount); err != nil {
		return err
	}
	// notify user
	_ = s.mail.SendBefore(userEmail, "Order Placed", "Thanks for your purchase!")
	// notify admin
	_ = s.mail.SendBefore(s.admin, "New Order", fmt.Sprintf("Order %s placed", id))
	return nil
}

func before() {
	fmt.Println("== DIP BEFORE ==")
	svc, _ := NewOrderServiceBefore("admin@example.com")
	_ = svc.PlaceOrderBefore("ORD-9001", 1499.00, "alice@example.com")
}
