package main

import (
	"../utils"
	"../utils/intcode"
	"fmt"
)

type XY struct {
	x, y int
}
type ASCII struct {
	computer *intcode.Program
	output   []int
	stardust int
}

func NewASCII(code string) *ASCII {
	return &ASCII{output: make([]int, 0), computer: intcode.ParseIntcodeProgram(code)}
}

func (a *ASCII) Start(inputs []byte) {
	go a.computer.Run()

	var i int
	for !a.computer.Done {
		select {
		case <-a.computer.InputNeeded:
			a.computer.In <- int(inputs[i])
			fmt.Print(string(inputs[i]))
			i++
		case c := <-a.computer.Out:
			if c < 256 {
				fmt.Print(string(c))
			} else {
				fmt.Println(c)
			}
		}
	}
}

func main() {
	lines := utils.ReadLines("input.txt")

	a := NewASCII(lines[0])

	a.Start([]byte(`
south
east
take mutex
east
take astronaut ice cream
south
take tambourine
north
west
south
south
west
south
take easter egg
west
west
`))
}

// https://docs.google.com/spreadsheets/d/1wctHjdE4p8ZJ4XpL_P4igwfmst4jZ-bwOI-d7o8f7Vs/edit?usp=sharing
