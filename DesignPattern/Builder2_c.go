package main

import "fmt"

//product
type house struct {
	walls  int
	pillar int
	door   int
	floor  int
}

//builder
type houseBuilder struct {
	walls  int
	pillar int
	door   int
	floor  int
}

func (hb *houseBuilder) buildWalls()  { hb.walls = 20 }
func (hb *houseBuilder) buildPillar() { hb.pillar = 20 }
func (hb *houseBuilder) buildDoor()   { hb.door = 4 }
func (hb *houseBuilder) buildFloor()  { hb.floor = 2 }

func (hb houseBuilder) buildHouse() house {

	return house{
		walls:  hb.walls,
		pillar: hb.pillar,
		door:   hb.door,
		floor:  hb.floor,
	}
}

type Director struct {
	hb *houseBuilder
}

func newDirector(b *houseBuilder) *Director {
	return &Director{
		hb: b,
	}
}

func (d *Director) buildHouseDirectoFunc() house {
	d.hb.buildDoor()
	d.hb.buildWalls()
	d.hb.buildFloor()
	d.hb.buildPillar()
	return d.hb.buildHouse()
}
func main() {
	builder := &houseBuilder{}
	director := newDirector(builder)

	house := director.buildHouseDirectoFunc()

	fmt.Printf("House: %+v\n", house)
}
