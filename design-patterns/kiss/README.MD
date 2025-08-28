# KISS (Keep It Simple, Stupid)

## 📖 Definition
Prefer the **simplest solution** that works. Avoid unnecessary complexity.

---

## ❌ BEFORE
- Feature flag check implemented as:
  - Generic rule engine with factories, registries, AND/OR combinators, goroutines.
- Overkill for a simple flag check → hard to read and maintain.

---

## ✅ AFTER
- Replaced with a plain function:
  - Rule: `(Tier ∈ {pro, enterprise} OR Country = IN) AND 20% rollout`.
- Code is clear and obvious.

---

## 🎯 Takeaway
KISS = **clarity over cleverness**.  
Complexity is not a badge of honor — simplicity wins.
