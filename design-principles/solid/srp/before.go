package main

import (
	"fmt"
)

// ❌ BEFORE: Violating SRP
// This UserService struct is doing TOO MUCH:
// - Business logic (create user)
// - Database operations (save to DB)
// - Communication (send welcome email)
//
// If requirements change (new DB or email system), we must edit this same file → hard to maintain.

type UserServiceBefore struct{}

func (u UserService) RegisterUserBefore(name string, email string) {
	// Business logic
	user := map[string]string{
		"name":  name,
		"email": email,
	}

	// Database logic
	fmt.Println("Connecting to database...")
	fmt.Printf("Saving user: %+v\n", user)

	// Email logic
	fmt.Printf("Sending welcome email to %s\n", email)
}

func before() {
	service := UserService{}
	service.RegisterUserBefore("Alice", "alice@example.com")
}
