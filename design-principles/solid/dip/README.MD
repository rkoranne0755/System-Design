# Dependency Inversion Principle (DIP)

## 📖 Definition
High-level modules should depend on **abstractions**, not on **concrete classes**.

---

## ❌ BEFORE
- `OrderService` directly created/used:
  - `MySQLClient` (DB).
  - `SMTPSender` (mailer).
- Tight coupling:
  - Couldn’t swap DB/email easily.
  - Hard to test (`OrderService` always used MySQL+SMTP).

---

## ✅ AFTER
- Defined interfaces: `Database`, `Mailer`, `Logger`.
- `OrderService` depends on these **interfaces**.
- Low-level details (MySQL, Postgres, SMTP, SES) implement them.
- In tests, used `InMemoryDB` + `NoopMailer`.

---

## 🎯 Takeaway
DIP makes code **flexible and testable**.  
High-level logic doesn’t care about low-level details — it only knows the **contract**.
