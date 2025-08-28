// File: design-patterns/solid/yagni/before.go
// Topic: YAGNI (BEFORE) — “You Aren’t Gonna Need It” anti-pattern
// Run via main.go
//
// Scenario:
// - We need to store and fetch Users by ID. That’s it (for now).
// - BEFORE: an over-engineered “enterprise-grade” repository with generic types,
//   specifications, pagination, soft-delete, audit trail, cache layer, and unit-of-work.
// - 90% of this is unused today → slows delivery, increases bugs & onboarding cost.

package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Domain we ACTUALLY need
type UserBefore struct {
	ID    string
	Name  string
	Email string
}

// ===== Over-engineered plumbing (not needed now) =====

// Generic ID abstraction (we only use string IDs…)
type ID[T any] struct{ Raw T }

// A giant generic repository interface
type RepositoryBefore[T any, IDT any] interface {
	SaveBefore(entity T) error
	FindByIDBefore(id ID[IDT]) (T, error)
	FindBefore(spec SpecificationBefore[T], page *PageRequestBefore) ([]T, *PageInfoBefore, error)
	SoftDeleteBefore(id ID[IDT]) error
	AuditTrailBefore(id ID[IDT]) ([]AuditEventBefore, error)
}

// Specification pattern
type SpecificationBefore[T any] interface{ IsSatisfiedBy(entity T) bool }

type EmailDomainSpecBefore struct {
	Domain string
}

func (s EmailDomainSpecBefore) IsSatisfiedBy(u UserBefore) bool {
	return strings.HasSuffix(strings.ToLower(u.Email), strings.ToLower(s.Domain))
}

// Pagination boilerplate
type PageRequestBefore struct{ Page, Size int }
type PageInfoBefore struct{ Total, Page, Size int }

// Audit trail we don’t use
type AuditEventBefore struct {
	At   time.Time
	What string
}

// In-memory cache layer we don’t need yet
type CacheBefore[K comparable, V any] struct{ store map[K]V }

func NewCacheBefore[K comparable, V any]() *CacheBefore[K, V] {
	return &CacheBefore[K, V]{store: map[K]V{}}
}
func (c *CacheBefore[K, V]) Get(k K) (V, bool) { v, ok := c.store[k]; return v, ok }
func (c *CacheBefore[K, V]) Set(k K, v V)      { c.store[k] = v }

// Unit of Work nobody asked for
type UnitOfWorkBefore interface {
	BeginBefore() error
	CommitBefore() error
	RollbackBefore() error
}
type NoopUoWBefore struct{}

func (NoopUoWBefore) BeginBefore() error    { return nil }
func (NoopUoWBefore) CommitBefore() error   { return nil }
func (NoopUoWBefore) RollbackBefore() error { return nil }

// Concrete user repo implementing the kitchen sink
type UserRepoBefore struct {
	data  map[string]UserBefore
	cache *CacheBefore[string, UserBefore]
	uow   UnitOfWorkBefore
}

func NewUserRepoBefore() *UserRepoBefore {
	return &UserRepoBefore{
		data:  map[string]UserBefore{},
		cache: NewCacheBefore[string, UserBefore](),
		uow:   NoopUoWBefore{},
	}
}

func (r *UserRepoBefore) SaveBefore(u UserBefore) error {
	_ = r.uow.BeginBefore()
	defer r.uow.CommitBefore()
	r.data[u.ID] = u
	r.cache.Set(u.ID, u)
	return nil
}

func (r *UserRepoBefore) FindByIDBefore(id ID[string]) (UserBefore, error) {
	if v, ok := r.cache.Get(id.Raw); ok {
		return v, nil
	}
	u, ok := r.data[id.Raw]
	if !ok {
		return UserBefore{}, errors.New("not found")
	}
	r.cache.Set(id.Raw, u)
	return u, nil
}

func (r *UserRepoBefore) FindBefore(spec SpecificationBefore[UserBefore], page *PageRequestBefore) ([]UserBefore, *PageInfoBefore, error) {
	var all []UserBefore
	for _, u := range r.data {
		if spec == nil || spec.IsSatisfiedBy(u) {
			all = append(all, u)
		}
	}
	// fake paging
	info := &PageInfoBefore{Total: len(all), Page: 1, Size: len(all)}
	return all, info, nil
}

func (r *UserRepoBefore) SoftDeleteBefore(id ID[string]) error {
	// pretend we mark a flag; we actually delete
	delete(r.data, id.Raw)
	return nil
}

func (r *UserRepoBefore) AuditTrailBefore(id ID[string]) ([]AuditEventBefore, error) {
	return []AuditEventBefore{
		{At: time.Now().Add(-time.Hour), What: "created"},
	}, nil
}

func before() {
	fmt.Println("== YAGNI BEFORE ==")
	repo := NewUserRepoBefore()
	_ = repo.SaveBefore(UserBefore{ID: "u1", Name: "Alice", Email: "alice@example.com"})
	u, _ := repo.FindByIDBefore(ID[string]{Raw: "u1"})
	fmt.Println("[BEFORE] got user:", u)
	// All other stuff (specs/paging/audit/soft-delete) is unused.
}
