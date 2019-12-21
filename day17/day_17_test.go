package main

import (
	//"fmt"
	"strings"
	"testing"
)

func TestAlignmentParams(t *testing.T) {
	m := buildMap(`..#..........
..#..........
#######...###
#.#...#...#.#
#############
..#...#...#..
..#####...^..`)
	expected := 76
	if actual := AlignmentParamSum(m); expected != actual {
		t.Fatalf("expected alignment parameters to be %v, got %v", expected, actual)
	}
}

func TestIdealPath(t *testing.T) {
	m := buildMap(`#######...#####
#.....#...#...#
#.....#...#...#
......#...#...#
......#...###.#
......#.....#.#
^########...#.#
......#.#...#.#
......#########
........#...#..
....#########..
....#...#......
....#...#......
....#...#......
....#####......`)
	expected := "R,8,R,8,R,4,R,4,R,8,L,6,L,2,R,4,R,4,R,8,R,8,R,8,L,6,L,2"
	if actual := IdealPath(m); expected != actual {
		t.Fatalf("expected ideal path to be %v, got %v", expected, actual)
	}
}

func buildMap(s string) map[XY]int {
	m := make(map[XY]int, len(s))
	for y, str := range strings.Split(s, "\n") {
		for x, c := range str {
			if int(c) != 46 {
				m[XY{x, y}] = int(c)
			}
		}
	}
	return m
}

func Equal(a, b []XY) bool {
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
