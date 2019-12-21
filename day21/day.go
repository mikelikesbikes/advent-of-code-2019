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

var robot = []int{int('<'), int('>'), int('v'), int('^')}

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

func (a *ASCII) LastOutput() int {
	return a.output[len(a.output)-1]
}

func main() {
	lines := utils.ReadLines("input.txt")

	a := NewASCII(lines[0])
	// (!A || !B || !C) && D
	// !(A && B && C) && D
	a.Start([]byte(`OR A J
AND B J
AND C J
NOT J J
AND D J
WALK
`))

	fmt.Println()
	b := NewASCII(lines[0])
	// (!(A && B && C) && D) && (E || H)
	b.Start([]byte(`OR A J
AND B J
AND C J
NOT J J
AND D J
OR E T
OR H T
AND T J
RUN
`))
}
