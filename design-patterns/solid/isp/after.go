// File: design-patterns/solid/isp/after.go
// Topic: ISP (AFTER) — Split small, client-specific interfaces + optional facades
// Run:   go run after.go
//
// Fix (ISP):
// - Break the fat interface into focused ones: EmailSender, SMSSender, PushSender.
// - Clients depend only on what they use → fewer accidental couplings, clearer contracts.
// - Concrete providers implement only the relevant interface(s).
// - Optionally add a thin facade (Notifier) that composes channel-specific interfaces.

package main

import (
	"errors"
	"fmt"
	"strings"
)

// Focused, client-specific interfaces (small surfaces).
type EmailSender interface {
	SendEmail(to, subject, htmlBody string) error
}
type SMSSender interface {
	SendSMS(to, text string) error
}
type PushSender interface {
	SendPush(deviceToken, title, body string) error
}

// Implementations can pick only what they support.

type SESMailer struct{} // Email only
func (s SESMailer) SendEmail(to, subject, htmlBody string) error {
	if !strings.Contains(to, "@") {
		return errors.New("invalid email")
	}
	fmt.Printf("[SES] to=%s | subject=%q | body(len)=%d\n", to, subject, len(htmlBody))
	return nil
}

type TwilioSMS struct{} // SMS only
func (t TwilioSMS) SendSMS(to, text string) error {
	if len(to) < 8 {
		return errors.New("invalid phone")
	}
	fmt.Printf("[Twilio] to=%s | text=%q\n", to, text)
	return nil
}

type FCM struct{} // Push only
func (f FCM) SendPush(deviceToken, title, body string) error {
	if deviceToken == "" {
		return errors.New("missing device token")
	}
	fmt.Printf("[FCM] token=%s | title=%q | body=%q\n", deviceToken, title, body)
	return nil
}

// Optional: a thin facade that composes the minimal sets.
// This is NOT a fat interface forced on clients — it’s a convenience object you
// can pass around when a caller truly needs multiple channels.
type Notifier struct {
	Email EmailSender // nil if not available
	SMS   SMSSender
	Push  PushSender
}

func (n Notifier) TrySendEmail(to, subject, body string) error {
	if n.Email == nil {
		return errors.New("email channel not configured")
	}
	return n.Email.SendEmail(to, subject, body)
}
func (n Notifier) TrySendSMS(to, text string) error {
	if n.SMS == nil {
		return errors.New("sms channel not configured")
	}
	return n.SMS.SendSMS(to, text)
}
func (n Notifier) TrySendPush(token, title, body string) error {
	if n.Push == nil {
		return errors.New("push channel not configured")
	}
	return n.Push.SendPush(token, title, body)
}

// CLIENTS now depend only on what they need.

type BillingAlerterAfter struct {
	Mail EmailSender // only email
}

func (b BillingAlerterAfter) SendInvoice(toEmail string) {
	_ = b.Mail.SendEmail(toEmail, "Your Invoice", "<h1>Invoice</h1>")
}

type OTPServiceAfter struct {
	SMS SMSSender // only sms
}

func (s OTPServiceAfter) SendOTPAfter(msisdn, code string) {
	_ = s.SMS.SendSMS(msisdn, fmt.Sprintf("Your OTP is %s", code))
}

type EngagementPingerAfter struct {
	Push PushSender // only push
}

func (p EngagementPingerAfter) Nudge(token string) {
	_ = p.Push.SendPush(token, "We miss you!", "Come back and check new features.")
}

func after() {
	fmt.Println("== AFTER: Segregated interfaces ==")

	// Wire only what’s needed:
	billing := BillingAlerterAfter{Mail: SESMailer{}}
	billing.SendInvoice("alice@example.com")

	otp := OTPServiceAfter{SMS: TwilioSMS{}}
	otp.SendOTPAfter("+911234567890", "274920")

	pinger := EngagementPingerAfter{Push: FCM{}}
	pinger.Nudge("dev-token-123")

	// If a caller truly needs multiple channels, use the facade explicitly:
	multi := Notifier{
		Email: SESMailer{},
		SMS:   TwilioSMS{},
		Push:  FCM{},
	}
	_ = multi.TrySendEmail("bob@example.com", "Welcome!", "<p>Hello</p>")
	_ = multi.TrySendSMS("+911234567890", "Your code is 112233")
	_ = multi.TrySendPush("dev-token-xyz", "Promo", "Flat 20% off")
}
