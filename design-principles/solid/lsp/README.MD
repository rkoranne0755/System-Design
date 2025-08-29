# Liskov Substitution Principle (LSP)

## 📖 Definition
Subtypes must be usable **as their base types** without breaking behavior.

---

## ❌ BEFORE
- `BulkSender` (a subtype of `EmailSender`) broke expectations:
  - ❌ Refused HTML emails.
  - ❌ Rejected long subjects instead of truncating.
  - ❌ Sent asynchronously (caller expected sync).
- Result: Code using `EmailSender` failed when given `BulkSender`.

---

## ✅ AFTER
- Made the **contract explicit**:
  - All senders must handle HTML, truncate subjects, and attempt send synchronously.
- For providers with limitations:
  - Added adapters (`HtmlDowngradingSender`, `SyncAdapter`) to wrap them.
- Now all `EmailSender` implementations behave consistently.

---

## 🎯 Takeaway
LSP ensures **polymorphism works safely**.  
Clients should not care which implementation they get — all must honor the same contract.
