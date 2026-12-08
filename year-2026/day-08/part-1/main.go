package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func findPassword(seed string, start int, pLen int) string {
	full := seed
	n := 0
	for len(full) < start+pLen {
		sub := full[n : n+n+1]
		n++
		full = full + reverseString(sub)
	}
	return full[start : start+pLen]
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
	seed := input[0][6:]
	passStart, err := strconv.Atoi(input[1][16:])
	if err != nil {
		panic(err)
	}
	passLen, err := strconv.Atoi(input[2][17:])
	if err != nil {
		panic(err)
	}
	pass := findPassword(seed, passStart-1, passLen)
	fmt.Printf("%s\n", pass)
}
