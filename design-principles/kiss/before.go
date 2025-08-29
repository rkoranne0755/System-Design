// File: design-patterns/solid/kiss/before.go
// Topic: KISS (BEFORE) — Over-engineering a simple feature flag check
// Run via main.go
//
// Scenario:
// - We just need to decide if a feature is enabled for a user
//   based on a couple of simple fields (tier/country/percentage).
// - BEFORE: an elaborate pluggable “rule engine” with registries, factories,
//   combinators, and goroutines → hard to read, test, and change.

package main

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"strings"
	"sync"
)

// User & simple feature input
type UserBefore struct {
	ID      string
	Email   string
	Tier    string // "free", "pro", "enterprise"
	Country string // "IN", "US", ...
}

type FeatureCheckInputBefore struct {
	Feature string
	User    UserBefore
}

// ===== Over-engineered rule engine =====

type EvaluatorBefore interface {
	EvaluateBefore(in FeatureCheckInputBefore) (bool, error)
	NameBefore() string
}

type TierEvaluatorBefore struct {
	Allowed []string
}

func (e TierEvaluatorBefore) EvaluateBefore(in FeatureCheckInputBefore) (bool, error) {
	for _, t := range e.Allowed {
		if strings.EqualFold(t, in.User.Tier) {
			return true, nil
		}
	}
	return false, nil
}
func (e TierEvaluatorBefore) NameBefore() string { return "tier" }

type CountryEvaluatorBefore struct {
	Allowed []string
}

func (e CountryEvaluatorBefore) EvaluateBefore(in FeatureCheckInputBefore) (bool, error) {
	for _, c := range e.Allowed {
		if strings.EqualFold(c, in.User.Country) {
			return true, nil
		}
	}
	return false, nil
}
func (e CountryEvaluatorBefore) NameBefore() string { return "country" }

type PercentageRolloutBefore struct {
	Percent uint8 // 0..100
}

func (p PercentageRolloutBefore) EvaluateBefore(in FeatureCheckInputBefore) (bool, error) {
	h := sha1.Sum([]byte(in.User.ID + ":" + in.Feature))
	b := binary.BigEndian.Uint32(h[:4]) % 100
	return uint8(b) < p.Percent, nil
}
func (p PercentageRolloutBefore) NameBefore() string { return "percent" }

// Combinators (AND/OR) — already too much for our tiny need
type AndBefore struct{ Left, Right EvaluatorBefore }

func (a AndBefore) EvaluateBefore(in FeatureCheckInputBefore) (bool, error) {
	var wg sync.WaitGroup
	wg.Add(2)
	var lres, rres bool
	var lerr, rerr error
	go func() { defer wg.Done(); lres, lerr = a.Left.EvaluateBefore(in) }()
	go func() { defer wg.Done(); rres, rerr = a.Right.EvaluateBefore(in) }()
	wg.Wait()
	if lerr != nil {
		return false, lerr
	}
	if rerr != nil {
		return false, rerr
	}
	return lres && rres, nil
}
func (a AndBefore) NameBefore() string { return "and" }

type OrBefore struct{ Left, Right EvaluatorBefore }

func (o OrBefore) EvaluateBefore(in FeatureCheckInputBefore) (bool, error) {
	lres, lerr := o.Left.EvaluateBefore(in)
	if lerr != nil {
		return false, lerr
	}
	if lres {
		return true, nil
	}
	return o.Right.EvaluateBefore(in)
}
func (o OrBefore) NameBefore() string { return "or" }

// Registry/Factory — unnecessary ceremony
type EvalFactoryBefore func(args ...any) (EvaluatorBefore, error)

var registryBefore = map[string]EvalFactoryBefore{
	"tier": func(args ...any) (EvaluatorBefore, error) {
		return TierEvaluatorBefore{Allowed: strSlice(args...)}, nil
	},
	"country": func(args ...any) (EvaluatorBefore, error) {
		return CountryEvaluatorBefore{Allowed: strSlice(args...)}, nil
	},
	"percent": func(args ...any) (EvaluatorBefore, error) {
		return PercentageRolloutBefore{Percent: uint8(args[0].(int))}, nil
	},
	"and": func(args ...any) (EvaluatorBefore, error) {
		return AndBefore{Left: args[0].(EvaluatorBefore), Right: args[1].(EvaluatorBefore)}, nil
	},
	"or": func(args ...any) (EvaluatorBefore, error) {
		return OrBefore{Left: args[0].(EvaluatorBefore), Right: args[1].(EvaluatorBefore)}, nil
	},
}

func BuildPolicyBefore() (EvaluatorBefore, error) {
	// “pro OR enterprise OR country IN” AND 20% rollout
	tiers, _ := registryBefore["tier"](sliceAny("pro", "enterprise")...)
	inIndia, _ := registryBefore["country"](sliceAny("IN")...)
	orTierCountry, _ := registryBefore["or"](tiers, inIndia)
	percent20, _ := registryBefore["percent"](20)

	return registryBefore["and"](orTierCountry, percent20)
}

func IsFeatureEnabledBefore(in FeatureCheckInputBefore) (bool, error) {
	policy, err := BuildPolicyBefore()
	if err != nil {
		return false, err
	}
	return policy.EvaluateBefore(in)
}

func strSlice(xs ...any) []string {
	out := make([]string, 0, len(xs))
	for _, x := range xs {
		out = append(out, x.(string))
	}
	return out
}
func sliceAny(xs ...string) []any {
	gen := make([]any, len(xs))
	for i, x := range xs {
		gen[i] = x
	}
	return gen
}

func before() {
	fmt.Println("== KISS BEFORE ==")
	in := FeatureCheckInputBefore{
		Feature: "beta-dashboard",
		User:    UserBefore{ID: "u-42", Email: "a@ex.com", Tier: "free", Country: "IN"},
	}
	ok, _ := IsFeatureEnabledBefore(in)
	fmt.Println("[BEFORE] enabled?", ok)
}
