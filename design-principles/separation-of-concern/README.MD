# Separation of Concerns (SoC)

## 📖 Definition
Split the system into **distinct layers**, each handling one concern.

---

## ❌ BEFORE
- `HandleCheckout` did EVERYTHING:
  - Validation, pricing, persistence, email, response formatting.
- Result:
  - Hard to test.
  - Any change (pricing, DB, email) risked breaking others.

---

## ✅ AFTER
- Split into clear parts:
  - `Validator` → input validation.
  - `PricingService` → business logic.
  - `OrderRepo` → persistence.
  - `Mailer` → notifications.
  - `Controller` → orchestration + response.
- Each part focused and swappable.

---

## 🎯 Takeaway
SoC makes systems **modular**.  
Each concern evolves independently, with clear boundaries.
