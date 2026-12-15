package main

import (
	"../utils"
	"fmt"
)

type XY struct {
	x, y int
}

func (a XY) adjacents() []XY {
	return []XY{
		{a.x + 1, a.y},
		{a.x, a.y + 1},
		{a.x - 1, a.y},
		{a.x, a.y - 1},
	}
}

type Vault struct {
	vault map[XY]string
	keys  map[string]XY
	pos   XY
}

func ParseVault(input []string) *Vault {
	vault := Vault{vault: make(map[XY]string, 0), keys: make(map[string]XY, 0)}
	for y, line := range input {
		for x, b := range line {
			if b != '#' {
				s := string(b)
				pos := XY{x, y}
				vault.vault[pos] = s
				if b == '@' || (int(b) >= int('a') && int(b) <= int('z')) {
					vault.keys[s] = pos
				}
			}
		}
	}
	return &vault
}

func difference(a, b []string) []string {
	mb := make(map[string]struct{}, len(b))
	for _, x := range b {
		mb[x] = struct{}{}
	}
	var diff []string
	for _, x := range a {
		if _, found := mb[x]; !found {
			diff = append(diff, x)
		}
	}
	return diff
}

func (v *Vault) ShortestPath(key string) int {
	keyToKey := v.keyToKey()
	fmt.Println(keyToKey)

	visited := make(map[string]Search, 0)
	visited[key] = Search{0, []string{}}
	queue := []string{key}

	for len(queue) > 0 {
		first := queue[0]
		queue = queue[1:]
		search := visited[first]
		for k, s2 := range keyToKey[first] {
			// if we have the keys needed to access the key, then proceed
			diff := difference(s2.keys, search.keys)
			fmt.Println(k)
			fmt.Println(s2.keys, search.keys, diff)
			if len(diff) == 0 {
				if _, v := visited[k]; !v {
					visited[k] = Search{search.dist + 1, keysNeeded}
					queue = append(queue, pos)
				}
			}
		}
	}
	return visited
	return 0
}

func findBounds(m map[XY]string) (XY, XY) {
	var minx, miny, maxx, maxy int
	for p := range m {
		if p.x < minx {
			minx = p.x
		}
		if p.y < miny {
			miny = p.y
		}
		if p.x > maxx {
			maxx = p.x
		}
		if p.y > maxy {
			maxy = p.y
		}
	}
	return XY{minx, miny}, XY{maxx, maxy}
}

func Render(m map[XY]string) {
	min, max := findBounds(m)
	for y := min.y - 1; y <= max.y+1; y++ {
		fmt.Print("\n")
		for x := min.x - 1; x <= max.x+1; x++ {
			b, found := m[XY{x, y}]
			if found {
				fmt.Print(b)
			} else {
				fmt.Print("#")
			}
		}
	}
	fmt.Println()
}

type Search struct {
	dist int
	keys []string
}

func distMap(m map[XY]string, src XY) map[XY]Search {
	visited := make(map[XY]Search, len(m))
	visited[src] = Search{0, []string{}}
	queue := []XY{src}

	for len(queue) > 0 {
		first := queue[0]
		queue = queue[1:]
		search := visited[first]
		for _, pos := range first.adjacents() {
			if tile, found := m[pos]; found {
				if _, v := visited[pos]; !v {
					keysNeeded := search.keys
					if door := int(tile[0]); door >= int('A') && door <= int('Z') {
						key := string(door - int('A') + int('a'))
						keysNeeded = append(keysNeeded, key)
					}
					visited[pos] = Search{search.dist + 1, keysNeeded}
					queue = append(queue, pos)
				}
			}
		}
	}
	return visited
}

func (v *Vault) keyToKey() map[string]map[string]Search {
	keyToKey := make(map[string]map[string]Search, len(v.keys))
	for key, _ := range v.keys {
		ktk := make(map[string]Search, len(v.keys))
		dist := distMap(v.vault, v.keys[key])
		for k, pos := range v.keys {
			if k != key {
				ktk[k] = dist[pos]
			}
		}
		keyToKey[key] = ktk
	}
	return keyToKey
}

func main() {
	lines := utils.ReadLines("input.txt")

	vault := ParseVault(lines)
	fmt.Println(vault.ShortestPath("@"))
}
