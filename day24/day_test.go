package main

import (
	"testing"
)

func TestEvolve(t *testing.T) {
	bugs := ParseBugs(`....#
#..#.
#..##
..#..
#....`)

	bugs.EvolveToCycle(neighbors)
	assertEqual(t, bugs.Biodiversity(), 2129920)
}

func TestEvolveRecursive(t *testing.T) {
	bugs := ParseBugs(`....#
#..#.
#..##
..#..
#....`)

	bugs.EvolveN(recursiveNeighbors, 10)
	assertEqual(t, len(bugs.alive), 99)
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
