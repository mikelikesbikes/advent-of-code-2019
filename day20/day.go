package main

import (
	"fmt"
	"image"

	"github.com/mikelikesbikes/advent-of-code-2019/utils"
)

// P is a wrapper around image.Point
type P image.Point

// Maze is a wrapper of the maze structure
type Maze struct {
	Portals map[P]P
	tiles   map[P]int
	start   P
	end     P
}

// ParseMaze returns a Maze struct pointer
func ParseMaze(input []string, width int) *Maze {
	labels := make(map[string][]P, 0)
	maze := &Maze{tiles: make(map[P]int, 0), Portals: make(map[P]P, 0)}
	for y := 2; y < len(input)-2; y++ {
		for x := 2; x < len(input[0])-2; x++ {
			// top row
			b := input[y][x]
			if b == '.' {
				p := P{x - 2, y - 2}

				var label string
				var dz int
				if y == 2 {
					label = string(input[y-2][x]) + string(input[y-1][x])
					dz = -1
				}
				if y == len(input)-3 {
					label = string(input[y+1][x]) + string(input[y+2][x])
					dz = -1
				}
				if x == 2 {
					label = string(input[y][x-2]) + string(input[y][x-1])
					dz = -1
				}
				if x == len(input[y])-3 {
					label = string(input[y][x+1]) + string(input[y][x+2])
					dz = -1
				}

				if y == 2+width-1 && (x > 2+width && x < len(input[y])-2-width) {
					label = string(input[y+1][x]) + string(input[y+2][x])
					dz = 1
				}
				if y == len(input)-2-width && (x > 2+width && x < len(input[y])-2-width) {
					label = string(input[y-2][x]) + string(input[y-1][x])
					dz = 1
				}
				if x == 2+width-1 && (y > 2+width && y < len(input)-2-width) {
					label = string(input[y][x+1]) + string(input[y][x+2])
					dz = 1
				}
				if x == len(input[y])-width-2 && (y > 2+width && y < len(input)-2-width) {
					label = string(input[y][x-2]) + string(input[y][x-1])
					dz = 1
				}

				maze.tiles[p] = dz
				if len(label) > 0 {
					labels[label] = append(labels[label], p)
				}
			}
		}
	}

	for label, pts := range labels {
		switch label {
		case "AA":
			maze.start = pts[0]
		case "ZZ":
			maze.end = pts[0]
		default:
			maze.Portals[pts[0]] = pts[1]
			maze.Portals[pts[1]] = pts[0]
		}
	}

	return maze
}

func (m *Maze) adjacents(pos P) []P {
	adj := []P{
		{pos.X + 1, pos.Y},
		{pos.X, pos.Y + 1},
		{pos.X - 1, pos.Y},
		{pos.X, pos.Y - 1},
	}
	if p2, ok := m.Portals[pos]; ok {
		adj = append(adj, p2)
	}
	return adj
}

// ShortestPath returns a number of steps of the shortest path through the maze
func (m *Maze) ShortestPath() int {
	visited := make(map[P]int, len(m.tiles))
	visited[m.start] = 0
	queue := []P{m.start}

	for len(queue) > 0 {
		first := queue[0]
		queue = queue[1:]
		dist := visited[first]
		for _, pos := range m.adjacents(first) {
			if _, v := visited[pos]; !v {
				if _, found := m.tiles[pos]; found {
					visited[pos] = dist + 1
					if pos == m.end {
						return visited[pos]
					}
					queue = append(queue, pos)
				}
			}
		}
	}
	return 0
}

// SearchNode beep
type SearchNode struct {
	p     P
	level int
	dist  int
}

// ShortestPathRecursive returns the number of steps of the shortest recursive path through the maze
func (m *Maze) ShortestPathRecursive() int {
	//	visited := make([]map[P]int, 1000)
	//	for i, _ := range visited {
	//		visited[i] = make(map[P]int, 0)
	//	}
	//	visited[0][m.start] = 0
	queue := []SearchNode{{m.start, 0, 0}}

	//for i := 0; i < 200; i++ {
	for len(queue) > 0 {
		first := queue[0]
		//fdz := m.tiles[first.p]
		queue = queue[1:]
		level := first.level
		//dist := visited[level-fdz][first.p]
		adj := m.adjacents(first.p)
		for _, pos := range adj {
			dz, found := m.tiles[pos]
			// ignore any adjacent not in tiles
			// first level (ignore any outer edge portals)
			// other levels (ignore start and end)
			if !found ||
				(first.level == 0 && dz < 0 && pos != m.start && pos != m.end) ||
				(first.level != 0 && (m.start == pos || m.end == pos)) {

				//if first.p == (P{11, 13}) && first.level == 0 {
				//	fmt.Println(
				//		pos,
				//		!found,
				//		(first.level == 0 && dz < 0 && pos != m.start && pos != m.end),
				//		(first.level != 0 && (m.start == pos || m.end == pos)),
				//	)
				//}
				continue
			}

			queue = append(queue, SearchNode{pos, level + dz, first.dist + 1})
			//if _, v := visited[level][pos]; !v {
			//	visited[level][pos] = dist + 1
			//	if pos == m.end && level == 0 {
			//		return visited[level][pos]
			//	}
			//	queue = append(queue, SearchNode{pos, level + dz})
			//}
		}
		if first.p == (P{14, 13}) {
			//		break
		}
	}
	fmt.Println(queue)
	//fmt.Println(visited[0])

	return 0
}

func main() {
	lines := utils.ReadLines("input.txt")

	maze := ParseMaze(lines, 29)
	fmt.Println(maze.ShortestPath())

	fmt.Println(maze.ShortestPathRecursive())
}
