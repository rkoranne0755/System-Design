# Open/Closed Principle (OCP)

## 📖 Definition
Software should be **open for extension**, but **closed for modification**.

---

## ❌ BEFORE
- A big `switch` in `charge()` handled payment methods:
  - `card`, `paypal`, `banktransfer` hardcoded.
- Adding new methods (UPI, ApplePay, Crypto) meant **editing the same function**.
- High risk of breaking existing logic.

---

## ✅ AFTER
- Defined a `PaymentMethod` interface (`Pay()`, `Name()`).
- Implementations: `CreditCard`, `PayPal`, `BankTransfer`, `UPI`, `ApplePay`.
- Core `PaymentProcessor` only depends on the interface.
- Adding a new method = just add a new type (no core changes).

---

## 🎯 Takeaway
OCP lets you **add new features safely** without modifying tested code.  
The system grows by **adding new classes**, not editing old ones.
