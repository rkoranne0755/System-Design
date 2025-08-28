// File: design-patterns/solid/yagni/after.go
// Topic: YAGNI (AFTER) — Build the simplest thing that works TODAY
// Run via main.go
//
// Fix (YAGNI):
// - Keep ONLY what we need now: save + get by ID.
// - Use straightforward types (string IDs).
// - No speculative features: no specs, no pagination, no cache, no UoW, no audit.
// - Easier to read, test, and change. Add complexity ONLY when it’s actually needed.

package main

import (
	"errors"
	"fmt"
)

type UserAfter struct {
	ID    string
	Name  string
	Email string
}

// Minimal repository that matches today’s requirements.
type UserRepoAfter struct {
	data map[string]UserAfter
}

func NewUserRepoAfter() *UserRepoAfter {
	return &UserRepoAfter{data: map[string]UserAfter{}}
}

func (r *UserRepoAfter) SaveAfter(u UserAfter) error {
	if u.ID == "" {
		return errors.New("id required")
	}
	r.data[u.ID] = u
	return nil
}

func (r *UserRepoAfter) GetByIDAfter(id string) (UserAfter, error) {
	u, ok := r.data[id]
	if !ok {
		return UserAfter{}, errors.New("not found")
	}
	return u, nil
}

// A thin service using the minimal repo.
type UserServiceAfter struct {
	repo *UserRepoAfter
}

func NewUserServiceAfter(repo *UserRepoAfter) *UserServiceAfter {
	return &UserServiceAfter{repo: repo}
}

func (s *UserServiceAfter) RegisterUserAfter(id, name, email string) error {
	return s.repo.SaveAfter(UserAfter{ID: id, Name: name, Email: email})
}

func (s *UserServiceAfter) GetUserAfter(id string) (UserAfter, error) {
	return s.repo.GetByIDAfter(id)
}

func after() {
	fmt.Println("== YAGNI AFTER ==")
	repo := NewUserRepoAfter()
	svc := NewUserServiceAfter(repo)

	_ = svc.RegisterUserAfter("u1", "Alice", "alice@example.com")
	u, _ := svc.GetUserAfter("u1")
	fmt.Println("[AFTER ] got user:", u)
}
