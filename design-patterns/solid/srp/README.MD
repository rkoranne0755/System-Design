# Single Responsibility Principle (SRP)

## 📖 Definition
A class/module should have **one reason to change** → it should do **one job only**.

---

## ❌ BEFORE
- `UserService` handled **too many concerns at once**:
  - Business logic (create user).
  - Database logic (save to DB).
  - Communication logic (send email).
- Result:
  - Changing DB OR email would force edits to `UserService`.
  - Hard to test and maintain.

---

## ✅ AFTER
- Split responsibilities into dedicated types:
  - `UserRepository` → persistence.
  - `EmailService` → notifications.
  - `UserService` → business orchestration.
- Each class has **one job** and can change independently.

---

## 🎯 Takeaway
SRP reduces **coupling** and increases **maintainability**.  
If one part changes (DB, email provider), business logic remains untouched.
