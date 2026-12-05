package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

type machine struct {
	nCntrs    int
	trgtCntrs []int
	buttons   [][]int
}

func machineFromString(s string) (*machine, error) {
	m := &machine{
		nCntrs:    0,
		trgtCntrs: []int{},
		buttons:   [][]int{},
	}
	s = s[strings.Index(s, "]")+2:]
	for string(s[0]) != "{" {
		endIdx := strings.Index(s, ")")
		button := []int{}
		for numStr := range strings.SplitSeq(s[1:endIdx], ",") {
			num, err := strconv.Atoi(numStr)
			if err != nil {
				return m, err
			}
			button = append(button, num)
		}
		s = s[endIdx+2:]
		m.buttons = append(m.buttons, button)
	}
	for numStr := range strings.SplitSeq(s[1:len(s)-1], ",") {
		num, err := strconv.Atoi(numStr)
		if err != nil {
			return m, err
		}
		m.nCntrs++
		m.trgtCntrs = append(m.trgtCntrs, num)
	}
	return m, nil
}

func nPresses(target []int, buttons [][]int, cache map[string]int) int {
	targetStr := fmt.Sprint(target)
	result, ok := cache[targetStr]
	if ok {
		return result
	}
	if slices.Equal(target, make([]int, len(target))) {
		return 0
	}
	bestRoute := math.MaxInt
	for _, combo := range combos(len(buttons)) {
		counter := 0
		remaining := slices.Clone(target)
		for _, cIdx := range combo {
			counter++
			for _, bIdx := range buttons[cIdx] {
				remaining[bIdx]--
			}
		}
		valid := true
		for i, n := range remaining {
			/* For reasons I still don't fully comprehend we can eliminate any
			thing which has an uneven counter
			*/
			if n < 0 || n%2 != 0 {
				valid = false
				break
			}
			remaining[i] /= 2
		}
		if !valid {
			continue
		}
		subRoute := nPresses(remaining, buttons, cache)
		if subRoute == math.MaxInt {
			continue
		}
		route := counter + 2*subRoute
		if route < bestRoute {
			bestRoute = route
		}
	}
	cache[targetStr] = bestRoute
	return bestRoute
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
	machines, err := readData(os.Args[1])
	if err != nil {
		panic(err)
	}
	counter := 0
	for _, line := range machines {
		m, err := machineFromString(line)
		if err != nil {
			panic(err)
		}
		cache := map[string]int{}
		counter += nPresses(m.trgtCntrs, m.buttons, cache)
	}
	fmt.Printf("%d\n", counter)
}
