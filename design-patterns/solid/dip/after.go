// File: design-patterns/solid/dip/after.go
// Topic: DIP (AFTER) — High-level depends on abstractions; concretes depend on them too
// Run:   go run main.go (in this folder)
//
// Fix:
// - Define small interfaces (DatabaseAfter, MailerAfter, LoggerAfter).
// - OrderServiceAfter receives abstractions via constructor (injection).
// - Low-level modules implement those interfaces.
// - Now we can swap MySQL/Postgres or SMTP/SES without touching OrderServiceAfter.
// - Unit testing is easy with stubs/mocks.

package main

import (
	"errors"
	"fmt"
)

// ----- Abstractions (interfaces) -----

type DatabaseAfter interface {
	ConnectAfter() error
	SaveOrderAfter(orderID string, amount float64) error
}

type MailerAfter interface {
	SendAfter(to, subject, body string) error
}

type LoggerAfter interface {
	InfoAfter(msg string)
	ErrorAfter(msg string)
}

// ----- Low-level implementations (multiple options) -----

// MySQL impl
type MySQLClientAfter struct{}

func (db MySQLClientAfter) ConnectAfter() error {
	fmt.Println("[MySQLAfter] connect")
	return nil
}
func (db MySQLClientAfter) SaveOrderAfter(orderID string, amount float64) error {
	fmt.Printf("[MySQLAfter] save order id=%s amount=%.2f\n", orderID, amount)
	return nil
}

// Postgres impl (drop-in replacement)
type PostgresClientAfter struct{}

func (db PostgresClientAfter) ConnectAfter() error {
	fmt.Println("[PostgresAfter] connect")
	return nil
}
func (db PostgresClientAfter) SaveOrderAfter(orderID string, amount float64) error {
	fmt.Printf("[PostgresAfter] save order id=%s amount=%.2f\n", orderID, amount)
	return nil
}

// SMTP mailer
type SMTPSenderAfter struct{}

func (s SMTPSenderAfter) SendAfter(to, subject, body string) error {
	if to == "" {
		return errors.New("smtpAfter: missing recipient")
	}
	fmt.Printf("[SMTPAfter] to=%s subject=%q body(len)=%d\n", to, subject, len(body))
	return nil
}

// SES mailer (alternative)
type SESEmailerAfter struct{}

func (s SESEmailerAfter) SendAfter(to, subject, body string) error {
	if to == "" {
		return errors.New("sesAfter: missing recipient")
	}
	fmt.Printf("[SESAfter] to=%s subject=%q body(len)=%d\n", to, subject, len(body))
	return nil
}

// Console logger
type ConsoleLoggerAfter struct{}

func (l ConsoleLoggerAfter) InfoAfter(msg string)  { fmt.Println("[INFO]", msg) }
func (l ConsoleLoggerAfter) ErrorAfter(msg string) { fmt.Println("[ERROR]", msg) }

// ----- High-level module (depends on abstractions only) -----

type OrderServiceAfter struct {
	db    DatabaseAfter
	mail  MailerAfter
	log   LoggerAfter
	admin string
}

func NewOrderServiceAfter(db DatabaseAfter, mail MailerAfter, log LoggerAfter, adminEmail string) (*OrderServiceAfter, error) {
	if db == nil || mail == nil || log == nil {
		return nil, errors.New("nil dependency")
	}
	if err := db.ConnectAfter(); err != nil {
		return nil, err
	}
	return &OrderServiceAfter{db: db, mail: mail, log: log, admin: adminEmail}, nil
}

func (s *OrderServiceAfter) PlaceOrderAfter(id string, amount float64, userEmail string) error {
	if err := s.db.SaveOrderAfter(id, amount); err != nil {
		s.log.ErrorAfter(fmt.Sprintf("save failed: %v", err))
		return err
	}
	// notify user
	_ = s.mail.SendAfter(userEmail, "Order Placed", "Thanks for your purchase!")
	// notify admin
	_ = s.mail.SendAfter(s.admin, "New Order", fmt.Sprintf("Order %s placed", id))
	s.log.InfoAfter(fmt.Sprintf("order %s processed", id))
	return nil
}

// ----- Test doubles (for unit tests / demos) -----

type InMemoryDBAfter struct {
	saved map[string]float64
}

func (m *InMemoryDBAfter) ConnectAfter() error {
	m.saved = make(map[string]float64)
	fmt.Println("[InMemoryDBAfter] ready")
	return nil
}
func (m *InMemoryDBAfter) SaveOrderAfter(orderID string, amount float64) error {
	m.saved[orderID] = amount
	fmt.Printf("[InMemoryDBAfter] saved %s=%.2f\n", orderID, amount)
	return nil
}

type NoopMailerAfter struct{}

func (n NoopMailerAfter) SendAfter(to, subject, body string) error {
	fmt.Printf("[NoopMailerAfter] (skip) to=%s subject=%q\n", to, subject)
	return nil
}

type CaptureLoggerAfter struct {
	msgs []string
}

func (c *CaptureLoggerAfter) InfoAfter(msg string)  { c.msgs = append(c.msgs, "INFO: "+msg) }
func (c *CaptureLoggerAfter) ErrorAfter(msg string) { c.msgs = append(c.msgs, "ERROR: "+msg) }

// ----- Demo -----

func after() {
	fmt.Println("== DIP AFTER ==")

	// 1) Realistic wiring: Postgres + SES + Console logger
	pg := PostgresClientAfter{}
	ses := SESEmailerAfter{}
	log := ConsoleLoggerAfter{}
	svc1, _ := NewOrderServiceAfter(pg, ses, log, "admin@example.com")
	_ = svc1.PlaceOrderAfter("ORD-1001", 799.00, "alice@example.com")

	// 2) Swapped wiring (no code changes in OrderServiceAfter): MySQL + SMTP
	mysql := MySQLClientAfter{}
	smtp := SMTPSenderAfter{}
	svc2, _ := NewOrderServiceAfter(mysql, smtp, log, "ops@example.com")
	_ = svc2.PlaceOrderAfter("ORD-1002", 1299.00, "bob@example.com")

	// 3) Test wiring: In-memory DB + Noop mailer + capture logger
	mem := &InMemoryDBAfter{}
	noMail := NoopMailerAfter{}
	capLog := &CaptureLoggerAfter{}
	svcTest, _ := NewOrderServiceAfter(mem, noMail, capLog, "qa@example.com")
	_ = svcTest.PlaceOrderAfter("ORD-T1", 10.00, "test@example.com")
	fmt.Println("[CapturedLogsAfter]", capLog.msgs)
}
