// File: design-patterns/solid/kiss/after.go
// Topic: KISS (AFTER) — A straightforward, readable check
// Run via main.go
//
// Fix (KISS):
// - Replace the complex engine with a tiny, explicit function.
// - Rules are visible at a glance; easy to change and test.
// - No factories, registries, or goroutines necessary.

package main

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"strings"
)

type UserAfter struct {
	ID      string
	Email   string
	Tier    string // "free" | "pro" | "enterprise"
	Country string // "IN", "US", ...
}

type FeatureCheckInputAfter struct {
	Feature string
	User    UserAfter
}

// Simple helper: percentage rollout stable per user+feature
func inRolloutAfter(userID, feature string, percent uint8) bool {
	if percent == 0 {
		return false
	}
	if percent >= 100 {
		return true
	}
	h := sha1.Sum([]byte(userID + ":" + feature))
	b := binary.BigEndian.Uint32(h[:4]) % 100
	return uint8(b) < percent
}

// KISS: encode the rules plainly
// Rule: enabled if (tier in {"pro","enterprise"} OR country == "IN") AND 20% rollout.
func IsFeatureEnabledAfter(in FeatureCheckInputAfter) bool {
	tier := strings.ToLower(in.User.Tier)
	isEligibleTier := tier == "pro" || tier == "enterprise"
	isEligibleCountry := strings.EqualFold(in.User.Country, "IN")
	if !(isEligibleTier || isEligibleCountry) {
		return false
	}
	return inRolloutAfter(in.User.ID, in.Feature, 20)
}

func after() {
	fmt.Println("== KISS AFTER ==")
	in := FeatureCheckInputAfter{
		Feature: "beta-dashboard",
		User:    UserAfter{ID: "u-42", Email: "a@ex.com", Tier: "free", Country: "IN"},
	}
	ok := IsFeatureEnabledAfter(in)
	fmt.Println("[AFTER ] enabled?", ok)
}
