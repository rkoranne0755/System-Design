# Interface Segregation Principle (ISP)

## 📖 Definition
Clients should not be forced to depend on methods they **do not use**.  
Prefer **many small interfaces** over one fat one.

---

## ❌ BEFORE
- `NotificationService` interface had 3 methods:
  - `SendEmail`, `SendSMS`, `SendPush`.
- Email-only provider (`EmailOnlyNotifier`) had to fake/return errors for SMS/Push.
- Clients (like `BillingAlerter`) only needed Email, but saw all 3 methods.

---

## ✅ AFTER
- Split into smaller interfaces:
  - `EmailSender`, `SMSSender`, `PushSender`.
- Clients depend only on what they need:
  - Billing → `EmailSender`.
  - OTP Service → `SMSSender`.
  - Engagement → `PushSender`.
- Optional: combined `Notifier` facade when multiple channels needed.

---

## 🎯 Takeaway
ISP keeps contracts **focused**.  
No more dummy implementations or irrelevant dependencies.
