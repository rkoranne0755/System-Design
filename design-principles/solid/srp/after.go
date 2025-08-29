package main

import (
	"fmt"
)

// ✅ AFTER: Applying SRP
// Each struct has ONE responsibility:
// - UserService → orchestrates registration
// - UserRepository → persistence logic
// - EmailService → sending emails
//
// Now, if we change the database (MySQL → Mongo)
// or switch email provider (SMTP → SendGrid),
// we only touch that specific struct.

type User struct {
	Name  string
	Email string
}

// Persistence concern
type UserRepositoryAfter struct{}

func (r UserRepositoryAfter) Save(user User) {
	fmt.Println("Connecting to database...")
	fmt.Printf("Saving user: %+v\n", user)
}

// Communication concern
type EmailService struct{}

func (e EmailService) SendWelcomeEmail(email string) {
	fmt.Printf("Sending welcome email to %s\n", email)
}

// Business logic concern
type UserService struct {
	Repo   UserRepositoryAfter
	Mailer EmailService
}

func (s UserService) RegisterUserAfter(name, email string) {
	user := User{Name: name, Email: email}
	s.Repo.Save(user)
	s.Mailer.SendWelcomeEmail(email)
}

func after() {
	repo := UserRepositoryAfter{}
	mailer := EmailService{}
	service := UserService{Repo: repo, Mailer: mailer}

	service.RegisterUserAfter("Alice", "alice@example.com")
}
