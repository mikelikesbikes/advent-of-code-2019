package main

import (
	"testing"
)

func Test(t *testing.T) {
}

func assertEqual(t *testing.T, actual, expected interface{}) {
	if actual != expected {
		t.Fatalf("expected %v, got %v", expected, actual)
	}
}

func Equal(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i, v := range a {
		if v != b[i] {
			return false
		}
	}
	return true
}
