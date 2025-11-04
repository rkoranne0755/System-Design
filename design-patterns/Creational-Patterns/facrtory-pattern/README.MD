# Factory Design Pattern

The **Factory Design Pattern** is one of the most widely used **creational design patterns**. It provides a way to **create objects without exposing the instantiation logic** to the client, and refers to the newly created objects using a common interface. It’s like a “factory” that produces objects based on some input or configuration.

---

## What is the Factory Pattern?

The Factory Pattern is a **design pattern that defines an interface for creating an object, but lets subclasses decide which class to instantiate**. It promotes **loose coupling** by eliminating the need for the client to know about the concrete classes being instantiated.

Instead of using `new` directly in the client code, the client asks a factory to create an object for it. This provides flexibility in **adding new object types** without changing the client code.

---

## Why Do We Need the Factory Pattern?

Without the Factory Pattern, you may face these issues:

1. **Tight Coupling**  
   The client needs to know the exact class to instantiate, making it dependent on specific implementations.

2. **Difficulty in Maintenance**  
   Every time you introduce a new type of object, you must modify the client code wherever `new` is used.

3. **Violation of Open/Closed Principle**  
   Client code needs modification for every new type, instead of being open for extension and closed for modification.

The Factory Pattern solves these problems by **centralizing object creation** and **abstracting the instantiation process**.

---

## Key Components of the Factory Pattern

1. **Product Interface / Abstract Class**  
   - Defines a common interface for all objects that the factory can create.  
   - Ensures the client can work with any concrete product via the same interface.

2. **Concrete Products**  
   - Specific implementations of the Product interface.  
   - Represent different types of objects that can be created.

3. **Factory / Creator**  
   - Declares a method for creating objects (often abstract).  
   - Can provide default behavior or delegate creation to subclasses.

4. **Concrete Factory**  
   - Implements the Factory method to instantiate concrete products.

---

## Benefits of the Factory Pattern

- **Decouples Client from Concrete Classes**  
  The client works with interfaces rather than specific classes.
  
- **Enhances Flexibility and Scalability**  
  Adding new products does not affect the client.

- **Encourages Code Reuse**  
  Factory logic can be reused for creating objects in multiple places.

- **Supports Polymorphism**  
  Clients can work with different types of objects through a common interface.

---

## Types of Factory Patterns

1. **Simple Factory (Not a formal pattern but widely used)**  
   - A single factory class creates objects based on a parameter.
   - Client code calls the factory and receives an object.

2. **Factory Method**  
   - Defines an interface for creating an object but allows subclasses to alter the type of object that will be created.
   - Common in frameworks where object creation is delegated to client subclasses.

3. **Abstract Factory**  
   - Provides an interface for creating **families of related objects** without specifying their concrete classes.
   - Useful when the system has multiple types of objects that should be created together.

---

## Example: Factory Method Pattern in Go

```go
package main

import "fmt"

// Step 1: Product interface
type Shape interface {
	Draw() string
}

// Step 2: Concrete Products
type Circle struct{}
func (c *Circle) Draw() string {
	return "Drawing a Circle"
}

type Square struct{}
func (s *Square) Draw() string {
	return "Drawing a Square"
}

// Step 3: Factory interface
type ShapeFactory interface {
	CreateShape() Shape
}

// Step 4: Concrete Factories
type CircleFactory struct{}
func (f *CircleFactory) CreateShape() Shape {
	return &Circle{}
}

type SquareFactory struct{}
func (f *SquareFactory) CreateShape() Shape {
	return &Square{}
}

// Step 5: Client code
func main() {
	var factory ShapeFactory

	// Create Circle
	factory = &CircleFactory{}
	circle := factory.CreateShape()
	fmt.Println(circle.Draw()) // Output: Drawing a Circle

	// Create Square
	factory = &SquareFactory{}
	square := factory.CreateShape()
	fmt.Println(square.Draw()) // Output: Drawing a Square
}
```

## Explanation:

1. **Shape interface** defines the common behavior (Draw) for all shapes.
2. **Circle** and **Square** are concrete implementations of the Shape interface.
3. **ShapeFactory interface** declares the CreateShape method for creating shapes.
4. **CircleFactory** and **SquareFactory** implement the ShapeFactory interface and are responsible for creating specific shapes.
5. Client code only knows about ShapeFactory and Shape interface. It is **decoupled from concrete classes**.
___
## When to Use the Factory Pattern

1. When a class cannot anticipate the type of objects it needs to create.
2. When a class wants its subclasses to specify the objects it creates.
3. To encapsulate object creation and promote loose coupling.
4. When your system needs to increase flexibility and maintainability by centralizing object creation.

## Real-world Analogy

Think of a **car factory**:

- **Product Interface:** Car
- **Concrete Products:** Sedan, SUV, Truck
- **Factory Interface:** CarFactory
- **Concrete Factories:** SedanFactory, SUVFactory, TruckFactory
- **Client:** Car dealership that requests cars from the factory without knowing how they are built.

## Advantages

1. Promotes loose coupling between client and concrete classes.
2. Makes it easy to introduce new products.
3. Centralizes and standardizes object creation.
4. Improves code maintainability and readability.

## Disadvantages

1. Can lead to excessive number of factory classes.
2. Can be overkill for simple object creation scenarios.
3. Adds complexity to the codebase in small projects.

## Summary

The Factory Pattern is a creational design pattern that decouples object creation from its usage, promotes flexibility, and supports maintainability in large codebases. It is widely used in real-world software systems where polymorphic object creation is required.