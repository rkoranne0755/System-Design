# 🧩 Principles vs Patterns — Cheat Sheet

This guide helps you draw the **clear line** between **design principles** and **design patterns**,  
and shows where different ideas (Factory, Builder, Saga, etc.) actually belong.

---

## 📖 1. Design Principles

### ✅ What they are
- **Guidelines / philosophies** that steer how we write code.
- They are **general rules**, not implementations.
- Apply **everywhere**, regardless of language, framework, or architecture.

### 🔑 Common Principles
| Principle | Stands for | Meaning | Example |
|-----------|------------|---------|---------|
| **S**RP | Single Responsibility | A class/module should do **one thing only**. | Split `UserService` into `UserRepo` + `EmailService`. |
| **O**CP | Open/Closed | Open for extension, closed for modification. | Add new shapes by adding classes, not editing `Area()` switch. |
| **L**SP | Liskov Substitution | Subtypes should be usable as their base type without breaking. | `Ostrich` should not implement `Bird.Fly()`. |
| **I**SP | Interface Segregation | Prefer many small interfaces over one fat one. | `EmailSender`, `SMSSender` instead of `NotificationService`. |
| **D**IP | Dependency Inversion | Depend on abstractions, not concretes. | `OrderService` depends on `DB interface`, not `MySQL`. |
| **DRY** | Don’t Repeat Yourself | No duplicated logic; extract and reuse. | Central `PricingEngine` instead of copy-pasted discount rules. |
| **KISS** | Keep It Simple, Stupid | Prefer the simplest working design. | One function instead of a full “rule engine” for a flag check. |
| **YAGNI** | You Aren’t Gonna Need It | Don’t build speculative features. | No audit trail or UoW if you only need `Save()` now. |
| **SoC** | Separation of Concerns | Split system into distinct layers. | Controllers, Services, Repos, Mailers separated. |

---

## 📖 2. Design Patterns

### ✅ What they are
- **Reusable solutions** to recurring problems in software design.
- Defined with **roles, participants, interactions**.
- Popularized by the **Gang of Four (GoF)** in *Design Patterns (1994)*.
- Often grouped into **Creational, Structural, Behavioral**.

---

### 🎨 GoF Patterns

#### 2.1 Creational (object creation)
> How to create objects flexibly without hardcoding `new`.

| Pattern | Problem Solved | Example |
|---------|----------------|---------|
| **Factory Method** | Choose which concrete class to create at runtime. | `PaymentFactory.Make("UPI")`. |
| **Abstract Factory** | Create **families** of related objects. | GUI toolkit producing `WinButton` or `MacButton`. |
| **Builder** | Construct complex objects step by step. | Building a `Car` with `Engine`, `Wheels`, `GPS`. |
| **Prototype** | Clone an existing object. | Copying a config/template object. |
| **Singleton** | Ensure one instance globally. | Logger, Config. |

---

#### 2.2 Structural (object composition)
> How to organize objects/classes into larger structures.

| Pattern | Problem Solved | Example |
|---------|----------------|---------|
| **Adapter** | Make incompatible interfaces work together. | `StripeAdapter` implements `PaymentGateway`. |
| **Facade** | Provide a simple API over a complex system. | `VideoConverter.Convert("mp4")`. |
| **Proxy** | Control access to another object. | Auth proxy for DB client. |
| **Decorator** | Add behavior without modifying code. | `LoggedRepo` wraps `Repo`. |
| **Composite** | Tree structure with uniform API. | `Folder` and `File` both implement `Node`. |
| **Bridge** | Decouple abstraction from implementation. | `Shape` + `Renderer` separated. |
| **Flyweight** | Reuse shared objects to save memory. | Character glyphs in a text editor. |

---

#### 2.3 Behavioral (object interaction)
> How objects communicate, delegate, and manage responsibility.

| Pattern | Problem Solved | Example |
|---------|----------------|---------|
| **Strategy** | Swap algorithms at runtime. | `PaymentStrategy` for card/UPI/crypto. |
| **Observer** | Publish-subscribe updates. | UI listeners, Event bus. |
| **Command** | Encapsulate requests as objects. | `Undo/Redo` in editors. |
| **State** | Change behavior by changing state. | `Order` in NEW/SHIPPED/CLOSED. |
| **Iterator** | Sequential access without exposing internals. | `for user in repo.Iterator()`. |
| **Mediator** | Central coordinator to reduce coupling. | ChatRoom manages User messages. |
| **Memento** | Save/restore object state. | Game checkpoints. |
| **Visitor** | Add new operations without changing classes. | `ASTVisitor` on compiler nodes. |
| **Template Method** | Skeleton of algorithm with overridable steps. | `DataParser` base class. |
| **Chain of Responsibility** | Pass request through chain of handlers. | Logging → Validation → Auth chain. |
| **Interpreter** | Language grammar parsing. | Simple calculator DSL. |

---

## 📖 3. Architectural Patterns

> Higher-level **system organization patterns**.

| Pattern | Problem Solved | Example |
|---------|----------------|---------|
| **Layered / Clean Architecture** | Strict separation between entities, use-cases, interfaces, infra. | Onion-like structure with dependencies pointing inward. |
| **Hexagonal (Ports & Adapters)** | Isolate domain from tech details (DB, UI, APIs). | Domain talks to “ports”; infra implements adapters. |
| **CQRS (Command Query Responsibility Segregation)** | Separate write model from read model. | Writes go to DB, reads served from optimized store. |
| **Event Sourcing** | State = log of events, not tables. | Banking ledger. |
| **Saga** | Manage distributed transactions across services. | E-commerce checkout across Payment, Inventory, Shipping. |
| **Event-Driven / Pub-Sub** | Loose coupling with events. | Kafka-driven microservices. |
| **Serverless** | Functions as unit of deployment. | AWS Lambda architecture. |

---

## 📖 4. Principles vs Patterns — Mental Model

- **Principles** → **Guidelines for code quality**  
  (SOLID, DRY, KISS, YAGNI, SoC).  
  Think: *“write clean, maintainable code.”*

- **GoF Patterns** → **Reusable class/interaction templates**  
  (Factory, Builder, Adapter, Strategy).  
  Think: *“how to structure classes/objects.”*

- **Architectural Patterns** → **System-level organization**  
  (Clean, Hexagonal, CQRS, Saga).  
  Think: *“how to structure whole applications.”*

---

## 📌 Quick Decision Table

| If you are thinking about… | Look at… |
|-----------------------------|-----------|
| “How do I write cleaner code?” | **Principles** |
| “How do I structure classes/objects to solve a problem?” | **GoF Patterns** |
| “How should my entire app/system be organized?” | **Architectural Patterns** |
| “Factory, Builder, Singleton” | **Creational (GoF Patterns)** |
| “Adapter, Facade, Proxy, Decorator” | **Structural (GoF Patterns)** |
| “Strategy, Observer, Command” | **Behavioral (GoF Patterns)** |
| “Saga, Clean, Hexagonal” | **Architectural Patterns** |

---

## 📝 TL;DR

- **Principles** = Philosophy (SOLID, DRY, KISS, YAGNI, SoC).  
- **Patterns** = Reusable design blueprints.  
  - **Creational** = Object creation (Factory, Builder).  
  - **Structural** = Object composition (Adapter, Facade).  
  - **Behavioral** = Object collaboration (Strategy, Observer).  
- **Architectural Patterns** = System-level structures (Clean, Hexagonal, Saga, CQRS).  

---
