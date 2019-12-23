package main

import (
	"container/list"
	"fmt"
	"testing"
)

func TestNewStack(t *testing.T) {
	deck := NewDeck(10)
	deck.dns()
	assertEqual(t, deck.cards, []int{9, 8, 7, 6, 5, 4, 3, 2, 1, 0})
	deck = NewDeck(10)
	deck.execute("deal into new stack")
	assertEqual(t, deck.cards, []int{9, 8, 7, 6, 5, 4, 3, 2, 1, 0})
}
func TestCut(t *testing.T) {
	deck := NewDeck(10)
	deck.cut(3)
	assertEqual(t, deck.cards, []int{3, 4, 5, 6, 7, 8, 9, 0, 1, 2})
	deck = NewDeck(10)
	deck.execute("cut 3")
	assertEqual(t, deck.cards, []int{3, 4, 5, 6, 7, 8, 9, 0, 1, 2})

	deck = NewDeck(10)
	deck.cut(-4)
	assertEqual(t, deck.cards, []int{6, 7, 8, 9, 0, 1, 2, 3, 4, 5})
	deck = NewDeck(10)
	deck.execute("cut -4")
	assertEqual(t, deck.cards, []int{6, 7, 8, 9, 0, 1, 2, 3, 4, 5})
}

func TestDeal(t *testing.T) {
	deck := NewDeck(10)
	deck.deal(3)

	assertEqual(t, deck.cards, []int{0, 7, 4, 1, 8, 5, 2, 9, 6, 3})
	//	deck = NewDeck(10)
	//	deck.execute("deal with increment 3")
	//	assertEqual(t, deck.cards, []int{0, 7, 4, 1, 8, 5, 2, 9, 6, 3})
}

func assertEqual(t *testing.T, actual, expected interface{}) {
	if !Equal(actual.(*list.List), expected.([]int)) {
		t.Fatalf("expected %v, got %v", expected, actual)
	}
}

func Equal(a *list.List, b []int) bool {
	if a.Len() != len(b) {
		return false
	}
	var table []int
	for el := a.Front(); el != nil; el = el.Next() {
		table = append(table, el.Value.(int))
	}
	fmt.Println("table", table)
	fmt.Println("slice", b)
	ai := a.Front()
	for _, v := range b {
		if v != ai.Value.(int) {
			return false
		}
		ai = ai.Next()
	}
	return true
}
