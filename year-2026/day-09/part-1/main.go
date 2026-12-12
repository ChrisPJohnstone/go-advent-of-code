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

func charBaseTime(c string) (int, error) {
	switch c {
	case charVertical:
		return timeVertical, nil
	case charHorizontal:
		return timeHorizontal, nil
	case charTL:
		return timeTL, nil
	case charTR:
		return timeTR, nil
	case charBL:
		return timeBL, nil
	case charBR:
		return timeBR, nil
	}
	return 0, fmt.Errorf("unable to parse %s", c)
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
	input, err := readData(os.Args[1])
	if err != nil {
		panic(err)
	}
	cfg := newConfig(input)
	newFound := true
	for newFound {
		newFound = false
		for _, p := range cfg.damaged {
			err := cfg.tryFixDamage(p)
			if err == nil {
				newFound = true
				break
			}
		}
	}
	counter := 0
	for y, line := range cfg.grid {
		for x, char := range line {
			base, err := charBaseTime(char)
			if err != nil {
				continue // ignoring damaged for now
			}
			pFX := x * positionFactorX
			pFY := y * positionFactorY
			pF := 1 + pFX + pFY
			counter += base * pF
		}
	}
	fmt.Printf("%d\n", counter)
}
