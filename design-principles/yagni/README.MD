# YAGNI (You Aren’t Gonna Need It)

## 📖 Definition
Don’t build features **“just in case”**. Only implement what you need **today**.

---

## ❌ BEFORE
- User repository had:
  - Generics, specifications, pagination, soft-delete, audit trail, cache, UoW.
- But current need = just `Save` and `GetByID`.
- 90% unused, extra work and complexity.

---

## ✅ AFTER
- Minimal repo: `Save()` and `GetByID()`.
- Simple service using it.
- Add pagination/audit later **when required**.

---

## 🎯 Takeaway
Build **for today’s needs**, not hypothetical futures.  
Complexity deferred = time saved.
