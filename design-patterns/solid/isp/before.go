// File: design-patterns/solid/isp/before.go
// Topic: ISP (BEFORE) — Fat interface forces clients to depend on what they don't use
// Run:   go run before.go
//
// Problem:
// - A single "do-it-all" NotificationService interface (Email, SMS, Push).
// - Many callers only need ONE channel, but are forced to depend on all.
// - Implementations end up with no-op methods / panics / meaningless stubs.
// - Changes to one method's contract ripple to all consumers (tight coupling).
package main

import (
	"errors"
	"fmt"
	"strings"
)

// Fat interface (anti-pattern): every client must know about every channel.
type NotificationService interface {
	SendEmail(to, subject, htmlBody string) error
	SendSMS(to, text string) error
	SendPush(deviceToken, title, body string) error
}

// Concrete implementation #1: SMTP + Twilio + FCM — can implement all three.
type FullStackNotifier struct{}

func (n FullStackNotifier) SendEmail(to, subject, htmlBody string) error {
	if !strings.Contains(to, "@") {
		return errors.New("invalid email")
	}
	fmt.Printf("[Email] to=%s | subject=%q | body(len)=%d\n", to, subject, len(htmlBody))
	return nil
}
func (n FullStackNotifier) SendSMS(to, text string) error {
	if len(to) < 8 {
		return errors.New("invalid phone")
	}
	fmt.Printf("[SMS] to=%s | text=%q\n", to, text)
	return nil
}
func (n FullStackNotifier) SendPush(deviceToken, title, body string) error {
	if deviceToken == "" {
		return errors.New("missing device token")
	}
	fmt.Printf("[Push] token=%s | title=%q | body=%q\n", deviceToken, title, body)
	return nil
}

// Concrete implementation #2: Email-only provider (e.g., SES).
// ❌ Forced to implement SMS/Push it does not support.
type EmailOnlyNotifier struct{}

func (n EmailOnlyNotifier) SendEmail(to, subject, htmlBody string) error {
	fmt.Printf("[EmailOnly] to=%s | subject=%q\n", to, subject)
	return nil
}
func (n EmailOnlyNotifier) SendSMS(to, text string) error {
	// ❌ ISP violation: client depending on NotificationService can call this by accident.
	// Implementer must fake it (return error) or panic. Both are bad design smells.
	return errors.New("SMS not supported by EmailOnlyNotifier")
}
func (n EmailOnlyNotifier) SendPush(deviceToken, title, body string) error {
	return errors.New("push not supported by emailOnlyNotifier")
}

// CLIENTS — each needs only one channel, but receive a fat interface.

type BillingAlerterBefore struct {
	Notifier NotificationService // only needs Email … but sees SMS/Push too
}

func (b BillingAlerterBefore) SendInvoiceBefore(toEmail string) {
	_ = b.Notifier.SendEmail(toEmail, "Your Invoice", "<h1>Invoice</h1>")
}

type OTPServiceBefore struct {
	Notifier NotificationService // only needs SMS
}

func (s OTPServiceBefore) SendOTPBefore(msisdn, code string) {
	// Accidental misuse risk: someone may “optimize” to Push later, which EmailOnly breaks.
	_ = s.Notifier.SendSMS(msisdn, fmt.Sprintf("Your OTP is %s", code))
}

type EngagementPingerBefore struct {
	Notifier NotificationService // only needs Push
}

func (p EngagementPingerBefore) NudgeBefore(token string) {
	_ = p.Notifier.SendPush(token, "We miss you!", "Come back and check new features.")
}

func before() {
	fmt.Println("== BEFORE: Fat interface ==")

	emailOnly := EmailOnlyNotifier{} // provider that supports only Email
	full := FullStackNotifier{}      // supports all

	// Works: billing uses email.
	BillingAlerterBefore{Notifier: emailOnly}.SendInvoiceBefore("alice@example.com")

	// 💥 Subtle risk: if someone wires EmailOnly into OTPService,
	// calls to SendSMS will error at runtime.
	OTPServiceBefore{Notifier: full}.SendOTPBefore("+911234567890", "274920")      // ok
	OTPServiceBefore{Notifier: emailOnly}.SendOTPBefore("+911234567890", "274920") // runtime error path (ignored here)
	EngagementPingerBefore{Notifier: full}.NudgeBefore("dev-token-123")            // ok
}
