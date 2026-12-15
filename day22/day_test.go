package main

import (
	"fmt"
	"strings"
	"testing"
)

func result(shuffler *Shuffler) []int {
	res := make([]int, shuffler.size)
	for i, _ := range res {
		res[shuffler.run(i)] = i
	}
	return res
}

func resultI(shuffler *Shuffler, cards []int) []int {
	fmt.Println(cards)
	res := make([]int, shuffler.size)
	for i, v := range cards {
		r := shuffler.runInverse(v)
		fmt.Println(i, v, r)
		res[i] = r
	}
	return res
}

var initial = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}

func TestNewStack(t *testing.T) {
	shuffler := &Shuffler{10, []string{"deal into new stack"}}
	res := result(shuffler)
	assertEqual(t, res, []int{9, 8, 7, 6, 5, 4, 3, 2, 1, 0})
}

func TestNewStackI(t *testing.T) {
	shuffler := &Shuffler{10, []string{"deal into new stack"}}
	res := resultI(shuffler, []int{9, 8, 7, 6, 5, 4, 3, 2, 1, 0})
	assertEqual(t, res, initial)
}

func TestCut(t *testing.T) {
	shuffler := &Shuffler{10, []string{"cut 3"}}
	res := result(shuffler)
	assertEqual(t, res, []int{3, 4, 5, 6, 7, 8, 9, 0, 1, 2})

	shuffler = &Shuffler{10, []string{"cut -4"}}
	res = result(shuffler)
	assertEqual(t, res, []int{6, 7, 8, 9, 0, 1, 2, 3, 4, 5})
}

func TestCutI(t *testing.T) {
	shuffler := &Shuffler{10, []string{"cut 3"}}
	fmt.Println("here")
	res := resultI(shuffler, []int{3, 4, 5, 6, 7, 8, 9, 0, 1, 2})
	assertEqual(t, res, initial)

	shuffler = &Shuffler{10, []string{"cut -4"}}
	res = resultI(shuffler, []int{6, 7, 8, 9, 0, 1, 2, 3, 4, 5})
	assertEqual(t, res, initial)
}

func TestDeal(t *testing.T) {
	shuffler := &Shuffler{10, []string{"deal with increment 3"}}
	res := result(shuffler)
	assertEqual(t, res, []int{0, 7, 4, 1, 8, 5, 2, 9, 6, 3})
}

func TestDealI(t *testing.T) {
	shuffler := &Shuffler{10, []string{"deal with increment 3"}}
	res := resultI(shuffler, []int{0, 7, 4, 1, 8, 5, 2, 9, 6, 3})
	assertEqual(t, res, initial)
}

func TestRun(t *testing.T) {
	var shuffler *Shuffler
	shuffler = &Shuffler{10, strings.Split(`deal with increment 7
deal into new stack
deal into new stack`, "\n")}
	assertEqual(t, result(shuffler), []int{0, 3, 6, 9, 2, 5, 8, 1, 4, 7})

	shuffler = &Shuffler{10, strings.Split(`cut 6
deal with increment 7
deal into new stack`, "\n")}
	assertEqual(t, result(shuffler), []int{3, 0, 7, 4, 1, 8, 5, 2, 9, 6})

	shuffler = &Shuffler{10, strings.Split(`deal with increment 7
deal with increment 9
cut -2`, "\n")}
	assertEqual(t, result(shuffler), []int{6, 3, 0, 7, 4, 1, 8, 5, 2, 9})

	shuffler = &Shuffler{10, strings.Split(`deal into new stack
cut -2
deal with increment 7
cut 8
cut -4
deal with increment 7
cut 3
deal with increment 9
deal with increment 3
cut -1`, "\n")}
	assertEqual(t, result(shuffler), []int{9, 2, 5, 8, 1, 4, 7, 0, 3, 6})
}

func assertEqual(t *testing.T, actual, expected interface{}) {
	if !Equal(actual.([]int), expected.([]int)) {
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
