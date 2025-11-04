
# Abstract Factory Pattern

## Introduction

The **Abstract Factory Pattern** is a **creational design pattern** that provides an interface for creating **families of related or dependent objects** without specifying their concrete classes. The pattern is used when the system needs to create a variety of objects, but the concrete classes of those objects are not known until runtime.

In simple terms, the **Abstract Factory Pattern** allows a client to create objects of different types (families) without knowing the specific class or implementation behind them. This promotes **loose coupling** between the client code and concrete product classes.

---

## Key Concepts

The Abstract Factory Pattern involves the following components:

1. **Abstract Products**:  
   - These define interfaces for a set of related products in a product family.
   - Each **abstract product** corresponds to a **distinct product type** (e.g., Chair, Sofa).

2. **Concrete Products**:  
   - These are the specific implementations of the abstract products.
   - For each product type, you will have different variants (e.g., VictorianChair, ModernChair).
   
3. **Abstract Factory**:  
   - Declares an interface for creating the abstract products.
   - It provides methods to create each of the abstract products in the product family (e.g., `createChair()`, `createSofa()`).

4. **Concrete Factories**:  
   - These implement the abstract factory interface and instantiate concrete products.
   - Each **concrete factory** corresponds to a specific variant of products (e.g., `VictorianFactory` creates `VictorianChair`, `VictorianSofa`).

5. **Client Code**:  
   - The client code works with the **abstract product interfaces** and the **abstract factory**.
   - The client doesn't need to know about the concrete products or their variations. It simply interacts with the factory to get the desired products.

---

## Why Use the Abstract Factory Pattern?

The **Abstract Factory Pattern** is useful in the following scenarios:

- **When your code needs to work with various families of related products**, but you don’t want to depend on the concrete classes of those products.
- When you want to **allow for future extensibility** in a flexible way. If new product families are introduced, you can extend the factory classes without modifying the client code.
- When you need to **encapsulate product creation** into one place and avoid creating objects directly in the client code.

---

## How to Implement the Abstract Factory Pattern?

Follow these steps to implement the Abstract Factory Pattern:

### 1. Map Out the Product Families and Variants
Start by mapping out a matrix of **distinct product types** vs **product variants** (for example, different types of chairs, sofas, etc.).

### 2. Declare Abstract Product Interfaces
Declare an interface or abstract class for each product type in the family. These interfaces define the operations that the concrete products must implement.

### 3. Implement Concrete Products
Create concrete classes that implement the abstract product interfaces. Each concrete product represents a variant of the product (e.g., Victorian Chair, Modern Sofa).

### 4. Declare the Abstract Factory Interface
Declare an interface for the factory, which will define methods for creating each product in the family (e.g., `createChair()`, `createSofa()`).

### 5. Implement Concrete Factories
Create concrete factory classes that implement the abstract factory interface and return the appropriate concrete product.

### 6. Create Factory Initialization
In your application, create and configure the concrete factory depending on the environment or configuration (e.g., `VictorianFactory` or `ModernFactory`).

### 7. Replace Direct Product Instantiation
Replace any direct calls to product constructors with calls to the **factory methods** provided by the concrete factory. This ensures that the client interacts only with the factory and doesn't need to know about specific product classes.

---

## Example: Abstract Factory Pattern in C++

Let’s implement a **furniture store** example where we have two families of products: **Victorian** and **Modern**. The Abstract Factory will allow the client to choose between these families.

```cpp
#include <iostream>
#include <memory>
#include <string>

// Abstract Products
class Chair {
public:
    virtual void sitOn() = 0;
    virtual ~Chair() = default;
};

class Sofa {
public:
    virtual void lieDown() = 0;
    virtual ~Sofa() = default;
};

// Concrete Products - Victorian
class VictorianChair : public Chair {
public:
    void sitOn() override {
        std::cout << "Sitting on a Victorian Chair" << std::endl;
    }
};

class VictorianSofa : public Sofa {
public:
    void lieDown() override {
        std::cout << "Lying on a Victorian Sofa" << std::endl;
    }
};

// Concrete Products - Modern
class ModernChair : public Chair {
public:
    void sitOn() override {
        std::cout << "Sitting on a Modern Chair" << std::endl;
    }
};

class ModernSofa : public Sofa {
public:
    void lieDown() override {
        std::cout << "Lying on a Modern Sofa" << std::endl;
    }
};

// Abstract Factory
class FurnitureFactory {
public:
    virtual std::unique_ptr<Chair> createChair() = 0;
    virtual std::unique_ptr<Sofa> createSofa() = 0;
    virtual ~FurnitureFactory() = default;
};

// Concrete Factories
class VictorianFactory : public FurnitureFactory {
public:
    std::unique_ptr<Chair> createChair() override {
        return std::make_unique<VictorianChair>();
    }

    std::unique_ptr<Sofa> createSofa() override {
        return std::make_unique<VictorianSofa>();
    }
};

class ModernFactory : public FurnitureFactory {
public:
    std::unique_ptr<Chair> createChair() override {
        return std::make_unique<ModernChair>();
    }

    std::unique_ptr<Sofa> createSofa() override {
        return std::make_unique<ModernSofa>();
    }
};

// Client Code
int main() {
    std::unique_ptr<FurnitureFactory> factory;
    bool isVictorian = true;  // Toggle this to switch product family

    if (isVictorian) {
        factory = std::make_unique<VictorianFactory>();
    } else {
        factory = std::make_unique<ModernFactory>();
    }

    auto chair = factory->createChair();
    chair->sitOn();

    auto sofa = factory->createSofa();
    sofa->lieDown();

    return 0;
}
````

---

### Explanation:

1. **Product Interfaces** (`Chair`, `Sofa`):

   * These are the abstract classes for the products that the factory creates.

2. **Concrete Products** (`VictorianChair`, `VictorianSofa`, `ModernChair`, `ModernSofa`):

   * These implement the product interfaces for their respective variants.

3. **Abstract Factory** (`FurnitureFactory`):

   * Declares the methods `createChair()` and `createSofa()` that are responsible for returning the abstract product types.

4. **Concrete Factories** (`VictorianFactory`, `ModernFactory`):

   * These implement the methods from the abstract factory and decide which concrete product to create (e.g., `VictorianChair` or `ModernChair`).

5. **Client Code**:

   * The client uses the factory interface to get products, unaware of which concrete product type is being instantiated. It is **decoupled** from the specific product classes.

---

## When to Use the Abstract Factory Pattern?

* When your system needs to work with multiple families of related products, but you don’t want it to depend on the concrete classes of those products.
* When you want to allow future extensibility without modifying the existing code.
* When the creation logic of products involves complex construction that can be abstracted.

---

## Relations with Other Patterns

* **Factory Method vs Abstract Factory**:

  * Factory Method is a simpler version where a single factory creates a single type of object. The Abstract Factory creates a family of related objects.

* **Abstract Factory vs Builder**:

  * **Builder** handles the construction of complex objects step-by-step, whereas **Abstract Factory** deals with creating families of related objects without specifying their exact classes.

* **Abstract Factory vs Prototype**:

  * **Prototype** creates new objects by cloning existing ones, whereas **Abstract Factory** creates new objects using factory methods.

---

## Summary

The **Abstract Factory Pattern** provides a way to create families of related objects without specifying their concrete classes. It promotes **flexibility**, **maintainability**, and **scalability** by abstracting product creation and ensuring that related objects are used together. By using this pattern, we can **decouple the client** from concrete implementations, making it easier to add new product families without affecting existing code.
