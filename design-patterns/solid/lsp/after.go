// File: design-patterns/solid/lsp/after.go
// Topic: LSP (AFTER) — Restoring substitutability with adapters and explicit contracts
// Run:   go run after.go
//
// Fix strategy:
// 1) Make the CONTRACT explicit and uniform: all EmailSender implementations must accept HTML,
//    must truncate long subjects, and must attempt delivery synchronously.
// 2) Where a provider can’t meet the contract (e.g., no HTML, async-only), wrap it with ADAPTERS:
//    - HtmlDowngradingSender: converts HTML → plain text before delegating.
//    - SyncAdapter: blocks until the async provider acknowledges an attempt (or errors if cannot).
//
// Result: Any EmailSender returned to callers now respects the same contract → LSP holds.

package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// -------------------- Explicit base contract --------------------
//
// CONTRACT (documented & enforced by helper policy functions):
// - Accepts HTML bodies (the adapter will downgrade if needed).
// - Synchronous attempt: Send returns after a delivery attempt.
// - Subjects are always truncated to a safe length (no hard errors).
type EmailSenderAfter interface {
	Send(to, subject, body string, isHTML bool) error
}

// -------------------- Policy helpers (shared, embedded behavior) --------------

const maxSubjectLen = 78

func validateEmailAfter(s string) error {
	re := regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	if !re.MatchString(s) {
		return fmt.Errorf("invalid email: %s", s)
	}
	return nil
}

func softTruncateAfter(s string, n int) string {
	if len(s) <= n {
		return s
	}
	if n <= 3 {
		return s[:n]
	}
	return s[:n-3] + "..."
}

func htmlToText(html string) string {
	// bare-bones "strip tags" to keep example short
	out := html
	out = strings.ReplaceAll(out, "<br>", "\n")
	out = regexp.MustCompile(`<[^>]+>`).ReplaceAllString(out, "")
	return strings.TrimSpace(out)
}

// -------------------- Well-behaved concrete sender (SMTP) ---------------------

type SMTPSenderAfter struct{}

func (s SMTPSenderAfter) Send(to, subject, body string, isHTML bool) error {
	if err := validateEmailAfter(to); err != nil {
		return err
	}
	subject = softTruncateAfter(subject, maxSubjectLen)

	// Simulate synchronous attempt
	fmt.Printf("[SMTP] To=%s | Subject=%q | HTML=%v | Body(len)=%d\n",
		to, subject, isHTML, len(body))
	return nil
}

// -------------------- Provider with limitations (BULK core) ------------------
//
// BulkCore cannot send HTML and is async-only. We DO NOT expose BulkCore directly
// as EmailSender. Instead, we wrap it so that the exposed value satisfies the
// base contract (adapters restore substitutability).

type BulkCore struct{}

func (b BulkCore) EnqueuePlain(to, subject, body string) error {
	// Minimal validation inside provider
	if to == "" || body == "" {
		return errors.New("bulk core: missing fields")
	}
	// Emulate async queueing
	go func() {
		time.Sleep(300 * time.Millisecond)
		fmt.Printf("[BULK-CORE] (async) To=%s | Subject=%q | Body(len)=%d\n",
			to, subject, len(body))
	}()
	return nil
}

// -------------------- Adapters to restore the contract -----------------------

// HtmlDowngradingSender converts HTML → text if provider lacks HTML support.
type HtmlDowngradingSender struct {
	Inner EmailSenderAfter
}

func (h HtmlDowngradingSender) Send(to, subject, body string, isHTML bool) error {
	if isHTML {
		body = htmlToText(body)
	}
	return h.Inner.Send(to, subject, body, false)
}

// SyncAdapter makes an async-only core behave synchronously to the caller.
// It blocks until the enqueue/attempt completes (or times out).
type SyncAdapter struct {
	Core *BulkCore
}

func (s SyncAdapter) Send(to, subject, body string, isHTML bool) error {
	if err := validateEmailAfter(to); err != nil {
		return err
	}
	// Enforce shared policy here, not in the core:
	subject = softTruncateAfter(subject, maxSubjectLen)
	if isHTML {
		body = htmlToText(body)
	}

	done := make(chan error, 1)
	go func() {
		done <- s.Core.EnqueuePlain(to, subject, body)
	}()

	select {
	case err := <-done:
		// "Attempted" means enqueued successfully and we know the result of that attempt now.
		return err
	case <-time.After(1 * time.Second):
		return errors.New("bulk sync adapter: timeout waiting for attempt")
	}
}

// Factory for a BULK sender that satisfies EmailSender (via adapters).
func NewBulkEmailSender() EmailSenderAfter {
	core := &BulkCore{}
	// Compose: async core → sync adapter (satisfy synchronous contract)
	adapted := SyncAdapter{Core: core}
	// Compose: add HTML downgrading capability
	return HtmlDowngradingSender{Inner: adapted}
}

// -------------------- Caller code (unchanged expectations) --------------------

func NotifyPasswordReset(sender EmailSenderAfter, to string) error {
	htmlBody := `<p>Click <a href="https://ex.com/reset">here</a> to reset your password.</p>`
	subject := strings.Repeat("Reset ", 20) // intentionally long

	if err := sender.Send(to, subject, htmlBody, true); err != nil {
		return fmt.Errorf("notify failed: %w", err)
	}
	return nil
}

func after() {
	// Both values conform to the same base contract → freely interchangeable.
	var smtp EmailSenderAfter = SMTPSenderAfter{}
	var bulk EmailSenderAfter = NewBulkEmailSender()

	fmt.Println("== Using SMTPSender ==")
	if err := NotifyPasswordReset(smtp, "alice@example.com"); err != nil {
		fmt.Println("ERROR:", err)
	}

	fmt.Println("\n== Using BULK (wrapped with adapters; LSP preserved) ==")
	if err := NotifyPasswordReset(bulk, "bob@example.com"); err != nil {
		fmt.Println("ERROR:", err)
	}
}
