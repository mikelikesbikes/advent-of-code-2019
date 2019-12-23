package main

import (
	"../utils"
	"container/list"
	"fmt"
	"regexp"
)

type Deck struct {
	cards *list.List
}

func NewDeck(n int) *Deck {
	cards := list.New()
	for i := 0; i < n; i++ {
		if i%1000000 == 0 {
			fmt.Println(i)
		}
		cards.PushBack(i)
	}
	return &Deck{cards}
}

func (d *Deck) dns() {
	rev := list.New()

	for d.cards.Len() > 0 {
		e := d.cards.Front()
		d.cards.Remove(e)
		rev.PushFront(e.Value)
	}

	d.cards = rev
}

func (d *Deck) cut(n int) {
	n = (d.cards.Len() + n) % d.cards.Len()

	cut := list.New()
	for i := 0; i < n; i++ {
		e := d.cards.Front()
		d.cards.Remove(e)
		cut.PushBack(e.Value)
	}
	d.cards.PushBackList(cut)
}

func (d *Deck) deal(inc int) {
	table := list.New()
	n, rem := d.cards.Len()/inc, d.cards.Len()%inc
	heads := []*list.Element{d.cards.Front()}
	for i := 1; i < inc; i++ {
		move := n
		if rem > 0 {
			move++
			rem--
		}
		heads = append([]*list.Element{heads[0]}, heads...)
		for ; move > 0; move-- {
			heads[0] = heads[0].Next()
		}
	}

	heads = append(heads[len(heads)-1:], heads[:len(heads)-1]...)

	for _, head := range heads {
		fmt.Println(head.Value)
	}

	for table.Len() < d.cards.Len() {
		for i, head := range heads {
			if table.Len() == d.cards.Len() {
				break
			}
			table.PushBack(head.Value)
			heads[i] = head.Next()
		}
	}

	d.cards = table
}

func (d *Deck) execute(command string) {
	dealNewStack := regexp.MustCompile(`^deal into new stack$`)
	dealWithIncrement := regexp.MustCompile(`^deal with increment (.*)$`)
	cut := regexp.MustCompile(`^cut (.*)$`)
	if matches := dealNewStack.FindStringSubmatch(command); len(matches) > 0 {
		d.dns()
	} else if matches := dealWithIncrement.FindStringSubmatch(command); len(matches) > 0 {
		//d.deal(utils.Atoi(matches[1]))
	} else if matches := cut.FindStringSubmatch(command); len(matches) > 0 {
		d.cut(utils.Atoi(matches[1]))
	}
}

func (d *Deck) run(commands []string) {
	for _, command := range commands {
		d.execute(command)
	}
}

func (d *Deck) indexOf(card int) int {
	el := d.cards.Front()
	for i := 0; i < d.cards.Len(); i++ {
		if el.Value == card {
			return i
		}
		el = el.Next()
	}
	return -1
}

func (d *Deck) cycleLength(commands []string) int {
	d.run(commands)
	var i int
	for i = 1; !ordered(d.cards); i++ {
	}
	return i
}

func ordered(cards *list.List) bool {
	e1 := cards.Front()
	for e1.Next() != nil {
		if e1.Value.(int) > e1.Next().Value.(int) {
			return false
		}
		e1 = e1.Next()
	}
	return true
}

func main() {
	lines := utils.ReadLines("input.txt")
	d := NewDeck(10007)
	d.run(lines)

	fmt.Println(d.indexOf(2019))

	d = NewDeck(119315717514047)
	//fmt.Println(d.cycleLength(lines))
}
