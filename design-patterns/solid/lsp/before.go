// File: design-patterns/solid/lsp/before.go
// Topic: LSP (BEFORE) — Violating Liskov Substitution Principle with email senders
// Run:   go run before.go
//
// LSP states: subtypes must be substitutable for their base type without breaking expectations.
// In this BEFORE example, a subtype strengthens preconditions and weakens postconditions,
// so plugging it where the base type is expected causes subtle bugs.

package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Base abstraction used across the codebase.
//
// CONTRACT (implicit expectations in callers):
// 1) Accepts both plain-text and HTML bodies (isHTML=true means HTML).
// 2) Attempts delivery synchronously (returns only after send attempt).
// 3) Subjects of any length are accepted; implementation will truncate if needed.
// 4) Validates email format consistently (same rules as other implementations).
type EmailSenderBefore interface {
	Send(to, subject, body string, isHTML bool) error
}

// -------------------- A well-behaved subtype (SMTP) ----------------------------

type SMTPSenderBefore struct{}

func (s SMTPSenderBefore) Send(to, subject, body string, isHTML bool) error {
	if err := validateEmailBefore(to); err != nil {
		return err
	}
	// Soft policy: truncate long subjects instead of failing (caller expects this).
	subject = softTruncateBefore(subject, 78)

	// Simulate synchronous delivery attempt.
	fmt.Printf("[SMTP] To=%s | Subject=%q | HTML=%v | Body(len)=%d\n",
		to, subject, isHTML, len(body))
	return nil
}

// -------------------- A problematic subtype (Bulk) ----------------------------
//
// This implementation violates the base contract in multiple ways:
// ❌ Strengthened preconditions: rejects HTML entirely.
// ❌ Strengthened preconditions: rejects subjects > 60 chars instead of truncating.
// ❌ Weakened postcondition: does NOT send synchronously; it enqueues and returns immediately.
//    Callers that depend on "attempted now" semantics will break.

type BulkSender struct{}

func (b BulkSender) Send(to, subject, body string, isHTML bool) error {
	if err := validateEmailBefore(to); err != nil {
		return err
	}

	// ❌ LSP violation: refuses HTML where the base contract said it's acceptable.
	if isHTML {
		return errors.New("bulk sender does not support HTML bodies")
	}

	// ❌ LSP violation: rejects long subject instead of truncating like others.
	if len(subject) > 60 {
		return errors.New("subject too long for bulk sender")
	}

	// ❌ LSP violation: asynchronous "send" — returns before any attempt is made.
	enqueueBackground(func() {
		time.Sleep(500 * time.Millisecond) // simulate background delay
		fmt.Printf("[BULK] (async) To=%s | Subject=%q | Body(len)=%d\n",
			to, subject, len(body))
	})
	return nil
}

// -------------------- Caller that relies on base CONTRACT ---------------------
//
// This function assumes:
// - HTML is okay.
// - Delivery attempt is synchronous (errors now, not later).
// - Long subjects will be truncated (never hard error).
func NotifyPasswordResetBefore(sender EmailSenderBefore, to string) error {
	htmlBody := `<p>Click <a href="https://ex.com/reset">here</a> to reset your password.</p>`
	subject := strings.Repeat("Reset ", 20) // long on purpose

	if err := sender.Send(to, subject, htmlBody, true); err != nil {
		// With BulkSender, this fails (HTML not supported), breaking substitutability.
		return fmt.Errorf("notify failed: %w", err)
	}
	// We expect at this point that an attempt was made.
	return nil
}

// -------------------- Helpers -------------------------------------------------

func validateEmailBefore(s string) error {
	re := regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	if !re.MatchString(s) {
		return fmt.Errorf("invalid email: %s", s)
	}
	return nil
}

func softTruncateBefore(s string, n int) string {
	if len(s) <= n {
		return s
	}
	if n <= 3 {
		return s[:n]
	}
	return s[:n-3] + "..."
}

func enqueueBackground(fn func()) {
	go fn()
}

func before() {
	var smtp EmailSenderBefore = SMTPSenderBefore{}
	var bulk EmailSenderBefore = BulkSender{}

	fmt.Println("== Using SMTPSenderBefore (works) ==")
	if err := NotifyPasswordResetBefore(smtp, "alice@example.com"); err != nil {
		fmt.Println("ERROR:", err)
	}

	fmt.Println("\n== Using BulkSender (violates LSP; breaks caller assumptions) ==")
	if err := NotifyPasswordResetBefore(bulk, "bob@example.com"); err != nil {
		fmt.Println("ERROR:", err)
	}
}
