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
	areas, err := readData(os.Args[1])
	if err != nil {
		panic(err)
	}
	counter := 1
	for _, a := range areas {
		cfg := newConfig(a)
		n, err := cfg.movesToShelter()
		if err != nil {
			panic(err)
		}
		counter *= n
	}
	fmt.Printf("%d\n", counter)
}
