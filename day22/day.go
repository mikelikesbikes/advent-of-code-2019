package main

import (
	"../utils"
	"fmt"
	"regexp"
)

type Shuffler struct {
	size     int
	commands []string
}

var dealNewStack = regexp.MustCompile(`^deal into new stack$`)
var dealWithIncrement = regexp.MustCompile(`^deal with increment (.*)$`)
var cut = regexp.MustCompile(`^cut (.*)$`)

func (s *Shuffler) execute(command string, pos int) int {
	var newPos int
	if matches := dealNewStack.FindStringSubmatch(command); len(matches) > 0 {
		newPos = s.size - pos - 1
	} else if matches := dealWithIncrement.FindStringSubmatch(command); len(matches) > 0 {
		inc := utils.Atoi(matches[1])
		newPos = (pos * inc) % s.size
	} else if matches := cut.FindStringSubmatch(command); len(matches) > 0 {
		cut := utils.Atoi(matches[1])
		newPos = (s.size + pos - cut) % s.size
	}
	return newPos
}

func (s *Shuffler) run(pos int) int {
	for _, command := range s.commands {
		pos = s.execute(command, pos)
	}
	return pos
}

func (s *Shuffler) runInverse(pos int) int {
	for _, command := range s.commands {
		pos = s.execute(command, pos)
	}
	fmt.Println(pos)
	return pos
}

func (s *Shuffler) runNInverse(n, pos int) int {
	return 0
}

func main() {
	lines := utils.ReadLines("input.txt")
	s := &Shuffler{10007, lines}
	pos := s.run(2019)
	fmt.Println(pos)
	fmt.Println(s.runInverse(pos))

	//d := &Shuffler{119315717514047, lines}
	//fmt.Println(d.runInverse(2020))
}
