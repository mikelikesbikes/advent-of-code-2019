package main

import (
	"../utils"
	"../utils/intcode"
	"fmt"
	"strings"
)

type XY struct {
	x, y int
}
type ASCII struct {
	computer *intcode.Program
	camera   map[XY]int
	stardust int
}

var robot = []int{int('<'), int('>'), int('v'), int('^')}

func NewASCII(code string) *ASCII {
	return &ASCII{camera: make(map[XY]int), computer: intcode.ParseIntcodeProgram(code)}
}

func (a *ASCII) Start() {
	go a.computer.Run()
	pos := XY{0, 0}
	for !a.computer.Done {
		select {
		case c := <-a.computer.Out:
			if c == 35 || c == 46 || includes(robot, c) {
				if c != 46 {
					a.camera[pos] = c
				}
				pos = XY{pos.x + 1, pos.y}
			} else if c == 10 {
				pos = XY{0, pos.y + 1}
			}
		}
	}
}

func (a *ASCII) StartP2() {
	a.computer.Memory[0] = 2
	inputs := []byte("A,A,B,B,C,B,C,B,C,A\nL,10,L,10,R,6\nR,12,L,12,L,12\nL,6,L,10,R,12,R,12\nn\n")
	var i int
	go a.computer.Run()
	for !a.computer.Done {
		select {
		case <-a.computer.InputNeeded:
			a.computer.In <- int(inputs[i])
			i++
		case c := <-a.computer.Out:
			a.stardust = c
			//fmt.Println(a.stardust)
			//fmt.Println(c)
		}
	}
}

func includes(s []int, e int) bool {
	for _, a := range s {
		if a == e {
			return true
		}
	}
	return false
}

func (a XY) Adjacent() []XY {
	return []XY{{a.x, a.y - 1}, {a.x, a.y + 1}, {a.x - 1, a.y}, {a.x + 1, a.y}}
}

func AlignmentParamSum(m map[XY]int) int {
	var ap []XY
	for pos, _ := range m {
		all := true
		for _, next := range pos.Adjacent() {
			if _, found := m[next]; !found {
				all = false
				break
			}
		}
		if all {
			ap = append(ap, pos)
		}
	}

	var sum int
	for _, a := range ap {
		sum += a.x * a.y
	}
	return sum
}

func IdealPath(m map[XY]int) string {
	// find robot pos and direction
	var robotPos XY
	var robotDir int
	for robotPos, robotDir = range m {
		if includes(robot, robotDir) {
			break
		}
	}
	fmt.Println(robotPos, string(robotDir))
	var path []string
	var turn, l int
	for {
		turn, robotDir = NextTurn(m, robotPos, robotDir)
		if turn == 0 {
			break
		}
		l, robotPos = MaxWalk(m, robotPos, robotDir)
		if l == 0 {
			break
		}
		fmt.Println(string(turn), fmt.Sprintf("%v", l))
		path = append(path, string(turn), fmt.Sprintf("%v", l))
	}

	return strings.Join(path, ",")
}

func NextTurn(m map[XY]int, pos XY, dir int) (int, int) {
	//fmt.Println(pos, string(dir))
	var turn byte
	var newDir byte
	switch dir {
	case int('^'):
		if _, found := m[XY{pos.x + 1, pos.y}]; found {
			turn = 'R'
			newDir = '>'
		}
		if _, found := m[XY{pos.x - 1, pos.y}]; found {
			turn = 'L'
			newDir = '<'
		}
	case int('v'):
		if _, found := m[XY{pos.x + 1, pos.y}]; found {
			turn = 'L'
			newDir = '>'
		}
		if _, found := m[XY{pos.x - 1, pos.y}]; found {
			turn = 'R'
			newDir = '<'
		}
	case int('>'):
		if _, found := m[XY{pos.x, pos.y - 1}]; found {
			turn = 'L'
			newDir = '^'
		}
		if _, found := m[XY{pos.x, pos.y + 1}]; found {
			turn = 'R'
			newDir = 'v'
		}
	case int('<'):
		if _, found := m[XY{pos.x, pos.y - 1}]; found {
			turn = 'R'
			newDir = '^'
		}
		if _, found := m[XY{pos.x, pos.y + 1}]; found {
			turn = 'L'
			newDir = 'v'
		}
	}
	//fmt.Println(string(turn), string(newDir))
	return int(turn), int(newDir)
}

func MaxWalk(m map[XY]int, pos XY, dir int) (int, XY) {
	for i := 0; ; i++ {
		var nPos XY
		switch dir {
		case int('>'):
			nPos = XY{pos.x + 1, pos.y}
		case int('<'):
			nPos = XY{pos.x - 1, pos.y}
		case int('^'):
			nPos = XY{pos.x, pos.y - 1}
		case int('v'):
			nPos = XY{pos.x, pos.y + 1}
		}
		if _, found := m[nPos]; !found {
			return i, pos
		}
		pos = nPos
	}
}

func main() {
	lines := utils.ReadLines("input.txt")
	ascii := NewASCII(lines[0])
	ascii.Start()
	fmt.Println(AlignmentParamSum(ascii.camera))
	fmt.Println(IdealPath(ascii.camera))

	ascii = NewASCII(lines[0])
	ascii.StartP2()
	fmt.Println(ascii.stardust)
}
