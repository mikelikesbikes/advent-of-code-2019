package main

import (
	"../utils"
	"fmt"
	"math"
	"strings"
)

type Point struct {
	X, Y, Z int
}

type Bugs struct {
	alive map[Point]bool
}

func ParseBugs(s string) *Bugs {
	m := make(map[Point]bool, 0)
	for y, line := range strings.Split(s, "\n") {
		for x, b := range line {
			if b == '#' {
				m[Point{x, y, 0}] = true
			}
		}
	}
	return &Bugs{m}
}

func (b *Bugs) Evolve(fn NeighborFn) {
	liveNeighbors := make(map[Point]int, 0)
	for point := range b.alive {
		for _, neighbor := range fn(point) {
			liveNeighbors[neighbor] += 1
		}
	}

	gen := make(map[Point]bool, 0)
	for point, liveCount := range liveNeighbors {
		if (b.alive[point] && liveCount == 1) ||
			(!b.alive[point] && (liveCount == 1 || liveCount == 2)) {
			gen[point] = true
		}
	}

	b.alive = gen
}

func (b *Bugs) EvolveN(fn NeighborFn, n int) {
	for i := 0; i < n; i++ {
		b.Evolve(fn)
	}
}

type NeighborFn func(Point) []Point

func (b *Bugs) EvolveToCycle(fn NeighborFn) {
	diversity := make(map[int]int, 0)
	for gen := 0; ; gen++ {
		biodiv := b.Biodiversity()
		if _, cycle := diversity[biodiv]; cycle {
			break
		}
		diversity[biodiv] = gen
		b.Evolve(fn)
	}
}

func neighbors(p Point) []Point {
	x, y := p.X, p.Y
	neighbors := make([]Point, 0)
	for _, n := range []Point{{x, y + 1, 0}, {x + 1, y, 0}, {x, y - 1, 0}, {x - 1, y, 0}} {
		if n.X >= 0 && n.X < 5 && n.Y >= 0 && n.Y < 5 {
			neighbors = append(neighbors, n)
		}
	}
	return neighbors
}

func recursiveNeighbors(p Point) []Point {
	x, y, z := p.X, p.Y, p.Z
	neighbors := make([]Point, 0)
	for _, n := range []Point{{x, y + 1, z}, {x + 1, y, z}, {x, y - 1, z}, {x - 1, y, z}} {
		if n.X < 0 {
			neighbors = append(neighbors, Point{1, 2, n.Z - 1})
		} else if n.X > 4 {
			neighbors = append(neighbors, Point{3, 2, n.Z - 1})
		} else if n.Y < 0 {
			neighbors = append(neighbors, Point{2, 1, n.Z - 1})
		} else if n.Y > 4 {
			neighbors = append(neighbors, Point{2, 3, n.Z - 1})
		} else if n.X == 2 && n.Y == 2 {
			if x == 1 {
				for cy := 0; cy < 5; cy++ {
					neighbors = append(neighbors, Point{0, cy, n.Z + 1})
				}
			} else if x == 3 {
				for cy := 0; cy < 5; cy++ {
					neighbors = append(neighbors, Point{4, cy, n.Z + 1})
				}
			} else if y == 1 {
				for cx := 0; cx < 5; cx++ {
					neighbors = append(neighbors, Point{cx, 0, n.Z + 1})
				}
			} else if y == 3 {
				for cx := 0; cx < 5; cx++ {
					neighbors = append(neighbors, Point{cx, 4, n.Z + 1})
				}
			}
		} else {
			neighbors = append(neighbors, n)
		}
	}
	return neighbors
}

func (b *Bugs) Biodiversity() int {
	return biodiversity(b.alive)
}

func (b *Bugs) Render() {
	for y := 0; y < 5; y++ {
		fmt.Println()
		for x := 0; x < 5; x++ {
			if b.alive[Point{x, y, 0}] {
				fmt.Print("#")
			} else {
				fmt.Print(".")
			}
		}
	}
}

func biodiversity(m map[Point]bool) int {
	var s int
	for k, _ := range m {
		index := k.Y*5 + k.X
		s += int(math.Pow(float64(2), float64(index)))
	}
	return s
}

func main() {
	lines := utils.ReadLines("input.txt")
	bugs := ParseBugs(strings.Join(lines, "\n"))
	bugs.EvolveToCycle(neighbors)
	fmt.Println(bugs.Biodiversity())

	bugs = ParseBugs(strings.Join(lines, "\n"))
	bugs.EvolveN(recursiveNeighbors, 200)
	fmt.Println(len(bugs.alive))
}
