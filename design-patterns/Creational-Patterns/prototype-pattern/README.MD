### **Prototype Pattern Overview**

The **Prototype Pattern** is a **creational design pattern** that allows you to **create new objects by cloning an existing object**, rather than by directly instantiating new ones. This pattern is particularly useful when the cost of creating a new instance of an object is **expensive** or **time-consuming**, but you can create **similar objects** by copying an existing one.

The pattern involves defining a **prototype interface** that declares a method for cloning itself. Concrete prototype classes implement this interface to allow the creation of copies of themselves.

---

### **Why Use the Prototype Pattern?**

The **Prototype Pattern** is useful when:

1. **Object creation is expensive or complex**:

   * Instead of creating an object from scratch, you can copy an existing one, which is faster and may save resources.

2. **You need multiple similar objects**:

   * When you need many similar objects but the process of creating them is costly, cloning saves time and computational resources.

3. **You need to change the object’s state while keeping its original structure**:

   * The Prototype pattern lets you copy an object, then modify the new object’s state without altering the original one.

4. **Reducing subclassing**:

   * When subclassing would lead to too many classes, the prototype pattern can help reduce the need for creating multiple subclasses.

---

### **How the Prototype Pattern Works**

The Prototype Pattern typically involves the following components:

1. **Prototype Interface**:

   * Defines the **`clone()`** method, which is used to clone the object.

2. **Concrete Prototype**:

   * Implements the `clone()` method to return a copy of the current object. Each concrete prototype class may have its own specific cloning logic.

3. **Client**:

   * The client interacts with the prototype class and uses the `clone()` method to create copies of the object.

---

### **When to Use the Prototype Pattern?**

* When **creating new instances** of an object is expensive (e.g., a complex object, or objects that require resources like network or disk IO).
* When you need to **create many similar objects** and don’t want to go through the full initialization process each time.
* When you want to **avoid the overhead of subclassing**. Instead of creating a hierarchy of objects, you can use prototypes to dynamically create copies of the objects.

---

### **Prototype Pattern Example in C++**

Let’s demonstrate the **Prototype Pattern** with a simple example: a **Document Manager** system, where we want to create copies of documents with similar structure but different content.

Here, we’ll define a **Document** class with different types (e.g., **TextDocument**), and we’ll use the **Prototype Pattern** to create clones of the documents.

---

### `Prototype Pattern in C++`

```cpp
#include <iostream>
#include <memory>
#include <string>

// Prototype interface
class Document {
public:
    virtual std::unique_ptr<Document> clone() const = 0;
    virtual void display() const = 0;
    virtual ~Document() = default;
};

// Concrete Prototype - TextDocument
class TextDocument : public Document {
private:
    std::string content;
public:
    TextDocument(const std::string& content) : content(content) {}

    // Clone method
    std::unique_ptr<Document> clone() const override {
        return std::make_unique<TextDocument>(*this);
    }

    void display() const override {
        std::cout << "Text Document: " << content << std::endl;
    }
};

// Concrete Prototype - SpreadsheetDocument
class SpreadsheetDocument : public Document {
private:
    int rows, columns;
public:
    SpreadsheetDocument(int rows, int columns) : rows(rows), columns(columns) {}

    // Clone method
    std::unique_ptr<Document> clone() const override {
        return std::make_unique<SpreadsheetDocument>(*this);
    }

    void display() const override {
        std::cout << "Spreadsheet Document: " << rows << "x" << columns << std::endl;
    }
};

// Client Code
int main() {
    // Create a TextDocument prototype
    TextDocument originalTextDoc("This is the original text document.");
    auto clonedTextDoc = originalTextDoc.clone();  // Cloning the document

    // Display both original and cloned documents
    originalTextDoc.display();  // Output: Text Document: This is the original text document.
    clonedTextDoc->display();   // Output: Text Document: This is the original text document.

    // Create a SpreadsheetDocument prototype
    SpreadsheetDocument originalSpreadsheet(10, 5);
    auto clonedSpreadsheet = originalSpreadsheet.clone();  // Cloning the document

    // Display both original and cloned spreadsheets
    originalSpreadsheet.display();  // Output: Spreadsheet Document: 10x5
    clonedSpreadsheet->display();   // Output: Spreadsheet Document: 10x5

    return 0;
}
```

---

### **Explanation of the Example**:

1. **Document Interface**:

   * Declares the `clone()` method and `display()` method that are common to all document types. It represents the **Prototype interface**.

2. **Concrete Prototypes**:

   * **TextDocument** and **SpreadsheetDocument** implement the `clone()` method to create a new instance (clone) of themselves. Each product type has its own specific clone behavior.

3. **Client**:

   * The client creates an initial document (prototype) and clones it using the `clone()` method. The cloned document behaves exactly like the original but can be modified separately.

---

### **When to Use the Prototype Pattern?**

1. **Expensive Object Creation**:

   * When creating objects is resource-intensive or involves complex setup, cloning an existing object can be more efficient.

2. **Multiple Similar Objects**:

   * If you need to create many similar objects with slight variations, using the prototype pattern allows you to clone the object and modify the required properties.

3. **Avoiding Subclassing**:

   * If subclassing would lead to an overwhelming number of classes, the Prototype pattern allows you to **reuse the same class** and create similar objects dynamically.

---

## Advantages of the Prototype Pattern

* **Performance**: Cloning is faster than creating new objects from scratch, especially when objects are complex.
* **Flexibility**: You can create various types of objects without modifying client code.
* **Simplicity**: Avoids the need for complex subclassing hierarchies for creating similar objects.

---

## Disadvantages of the Prototype Pattern

* **Complex Cloning**:

  * The clone method may need to perform deep cloning for objects containing references to other objects. This can add complexity to the pattern.
* **Requires Prototype Interface**:

  * You need to ensure that all concrete objects implement the clone method, which may require extra boilerplate code.

---

## Summary

The **Prototype Pattern** is a **creational design pattern** that allows you to **clone objects** instead of creating new ones from scratch. It is beneficial when object creation is expensive or when many similar objects need to be created. By using prototypes, we can efficiently create copies of objects with a common interface, ensuring the system is flexible and can easily extend or modify without affecting the core design.

This pattern is ideal when you need to **duplicate objects** or when an object’s creation process is too costly to repeat.
