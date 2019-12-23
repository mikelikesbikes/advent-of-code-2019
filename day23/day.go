package main

import (
	"../utils"
	"../utils/intcode"
	"container/list"
	"fmt"
)

type Network struct {
	computers  []*intcode.Program
	packets    map[int]*list.List
	nat        Packet
	packetChan chan Packet
	idleChan   chan Status
}

type Packet struct {
	Adr  int
	X, Y int
}

type Status struct {
	Adr  int
	idle bool
}

func NewNetwork(code string) *Network {
	computers := make([]*intcode.Program, 50)
	packets := make(map[int]*list.List, 50)
	for i, _ := range computers {
		computers[i] = intcode.ParseIntcodeProgram(code)
		packets[i] = list.New()
	}
	return &Network{
		computers:  computers,
		packets:    packets,
		packetChan: make(chan Packet),
		idleChan:   make(chan Status),
	}
}

func (n *Network) Start() {
	for i, c := range n.computers {
		go c.Run()
		go func(i int, computer *intcode.Program) {
			<-computer.InputNeeded
			computer.In <- i
			for {
				select {
				case <-computer.InputNeeded:
					if n.packets[i].Len() > 0 {
						n.idleChan <- Status{i, false}
						packet := n.packets[i].Front().Value.(Packet)
						computer.In <- packet.X
						<-computer.InputNeeded
						computer.In <- packet.Y
						n.packets[i].Remove(n.packets[i].Front())
					} else {
						n.idleChan <- Status{i, true}
						computer.In <- -1
					}
				case adr := <-computer.Out:
					x, y := <-computer.Out, <-computer.Out
					n.packetChan <- Packet{adr, x, y}
					n.idleChan <- Status{i, false}
				}
			}
		}(i, c)
	}
}

func main() {
	lines := utils.ReadLines("input.txt")
	network := NewNetwork(lines[0])

	network.Start()
loop1:
	for {
		select {
		case packet := <-network.packetChan:
			if packet.Adr == 255 {
				fmt.Println(packet.Y)
				break loop1
			}
			network.packets[packet.Adr].PushBack(packet)
		case <-network.idleChan:
		}
	}

	network = NewNetwork(lines[0])

	network.Start()
	var prevNatY int
	status := make(map[int]bool, 50)
	for i := 0; i < 50; i++ {
		status[i] = false
	}
loop:
	for {
		select {
		case packet := <-network.packetChan:
			if packet.Adr == 255 {
				network.nat = packet
			} else {
				network.packets[packet.Adr].PushBack(packet)
			}
		case statusPacket := <-network.idleChan:
			status[statusPacket.Adr] = statusPacket.idle
			networkIdle := true
			for k, v := range status {
				if !v || network.packets[k].Len() > 0 {
					networkIdle = false
					break
				}
			}
			if networkIdle {
				if prevNatY == network.nat.Y {
					break loop
				}
				prevNatY = network.nat.Y
				packet := Packet{0, network.nat.X, network.nat.Y}
				network.packets[0].PushBack(packet)
			}
		}
	}
	fmt.Println(prevNatY)
}
