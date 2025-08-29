# 📘 Design Principles — Master Index

This repo demonstrates **core design principles** with **Go code examples**.  
Each principle has:  
- **Before code** → shows the problem.  
- **After code** → shows the improved solution.  
- **README.MD** → explains the principle at a higher level (non-technical summary).

---

## 🔑 Principles Covered

### 1. SOLID
- [SRP — Single Responsibility Principle](solid/srp/README.MD)  
- [OCP — Open/Closed Principle](solid/ocp/README.MD)  
- [LSP — Liskov Substitution Principle](solid/lsp/README.MD)  
- [ISP — Interface Segregation Principle](solid/isp/README.MD)  
- [DIP — Dependency Inversion Principle](solid/dip/README.MD)  

### 2. Other Core Principles
- [DRY — Don’t Repeat Yourself](dry/README.MD)  
- [KISS — Keep It Simple, Stupid](kiss/README.MD)  
- [YAGNI — You Aren’t Gonna Need It](yagni/README.MD)  
- [SoC — Separation of Concerns](separation-of-concern/README.MD)  

---

## 🧠 How to Use
1. Start by reading the `README.MD` inside each folder for a **high-level explanation**.  
2. Then open the `before.go` and `after.go` files to see how the principle is applied in practice.  
3. Run the examples with:
   ```bash
   go run before.go
   go run after.go
