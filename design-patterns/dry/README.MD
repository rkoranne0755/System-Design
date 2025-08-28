# DRY (Don’t Repeat Yourself)

## 📖 Definition
Avoid duplicating logic. Extract and reuse a **single source of truth**.

---

## ❌ BEFORE
- `CheckoutHandler` and `QuoteService` both duplicated pricing rules:
  - Discount, shipping, tax logic copy-pasted.
- Any change (tax rate, discount cap) required edits in multiple places.

---

## ✅ AFTER
- Introduced `PricingEngine` with:
  - `subtotal()`, `discount()`, `shipping()`, `tax()`.
- Both checkout and quote call this engine.
- All rules live in one place.

---

## 🎯 Takeaway
DRY reduces **bugs & maintenance costs**.  
Update once → reflected everywhere.
