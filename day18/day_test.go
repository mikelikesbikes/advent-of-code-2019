package main

import (
	//"fmt"
	"strings"
	"testing"
)

type Example struct {
	s        string
	expected int
}

var examples []Example = []Example{
	{
		`#########
#b.A.@.a#
#########`,
		8,
	},
	{
		`########################
#f.D.E.e.C.b.A.@.a.B.c.#
######################.#
#d.....................#
########################`,
		86,
	},
	{
		`########################
#...............b.C.D.f#
#.######################
#.....@.a.B.c.d.A.e.F.g#
########################`,
		132,
	},
	{
		`#################
#i.G..c...e..H.p#
########.########
#j.A..b...f..D.o#
########@########
#k.E..a...g..B.n#
########.########
#l.F..d...h..C.m#
#################`,
		136,
	},
	{
		`########################
#@..............ac.GI.b#
###d#e#f################
###A#B#C################
###g#h#i################
########################`,
		81,
	},
}

func assertEqual(t *testing.T, actual, expected interface{}) {
	if actual != expected {
		t.Fatalf("expected %v, got %v", expected, actual)
	}
}

func TestWalkPath(t *testing.T) {
	m := ParseVault(strings.Split(`#########
#b.A.@.a#
#########`, "\n"))

	assertEqual(t, m.keys["@"], XY{5, 1})
}

func TestShortestPath(t *testing.T) {
	for _, ex := range examples {
		v := ParseVault(strings.Split(ex.s, "\n"))
		assertEqual(t, v.ShortestPath("@"), ex.expected)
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
