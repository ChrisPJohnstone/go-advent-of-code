package main

import (
	"errors"
	"fmt"
	"os"
)

type pos struct {
	x int
	y int
}

func isOriented(g [][]int) bool {
	known := map[int]pos{
		1: {x: light1X, y: light1Y},
		2: {x: light2X, y: light2Y},
		3: {x: light3X, y: light3Y},
	}
	found := make(map[int]pos)
	for y, line := range g {
		for x, l := range line {
			if l == 1 || l == 2 || l == 3 {
				found[l] = pos{x: x, y: y}
			}
		}
	}
	for i := range len(known) - 1 {
		k1 := i + 1
		k2 := i + 2
		dXKnown := known[k1].x - known[k2].x
		dXFound := found[k1].x - found[k2].x
		if dXKnown != dXFound {
			return false
		}
		dYKnown := known[k1].y - known[k2].y
		dYFound := found[k1].y - found[k2].y
		if dYKnown != dYFound {
			return false
		}
	}
	return true
}

func main() {
	switch len(os.Args) {
	case 1:
		err := errors.New("no argument provided")
		panic(err)
	case 2:
	default:
		err := errors.New("multiple arguments provided, only one supported")
		panic(err)
	}
	connections, err := readData(os.Args[1])
	if err != nil {
		panic(err)
	}
	cfg, err := newConfig(connections)
	if err != nil {
		panic(err)
	}
	g := drawGrid(cfg)
	for range 2 { // flip
		escape := false
		for range 4 { // rotation
			if isOriented(g) {
				escape = true
				break
			}
			g = rotateGrid(g, cfg.sideLen)
		}
		if escape {
			break
		}
		g = flipGrid(g, cfg.sideLen)
	}
	var l1 pos
	var lTarget pos
	for y, line := range g {
		for x, l := range line {
			if l == 1 {
				l1 = pos{x: x, y: y}
			}
			if l == targetLight {
				lTarget = pos{x: x, y: y}
			}
		}
	}
	dX := lTarget.x - l1.x
	dY := lTarget.y - l1.y
	targetX := light1X + dX
	targetY := light1Y + dY
	fmt.Printf("%d,%d\n", targetX, targetY)
}
