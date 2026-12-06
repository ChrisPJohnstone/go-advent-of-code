package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func parseConnections(s []string) (map[int][]int, error) {
	output := make(map[int][]int)
	for _, line := range s {
		nextIdx := strings.Index(line, connDelim)
		l1, err := strconv.Atoi(line[:nextIdx])
		if err != nil {
			panic(err)
		}
		line = line[nextIdx+1:]
		parsing := true
		for parsing {
			nextIdx = strings.Index(line, extraDelim)
			var l2Str string
			if nextIdx == -1 {
				l2Str = line
				parsing = false
			} else {
				l2Str = line[:nextIdx]
				line = line[nextIdx+1:]
			}
			l2, err := strconv.Atoi(l2Str)
			if err != nil {
				panic(err)
			}
			output[l1] = append(output[l1], l2)
			output[l2] = append(output[l2], l1)
		}
	}
	return output, nil
}

func lightPop(s []int, val int) []int {
	i := slices.Index(s, val)
	return slices.Concat(s[:i], s[i+1:])
}

func removeLight(connections map[int][]int, light int) map[int][]int {
	for _, l := range connections[light] {
		connections[l] = lightPop(connections[l], light)
	}
	delete(connections, light)
	return connections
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
	connections, err := parseConnections(input)
	if err != nil {
		panic(err)
	}
	for len(connections) > 1 {
		nConnections := make(map[int][]int)
		for l, c := range connections {
			lenC := len(c)
			nConnections[lenC] = append(nConnections[lenC], l)
		}
		keys := slices.Sorted(maps.Keys(nConnections))
		for _, l := range nConnections[keys[0]] {
			connections = removeLight(connections, l)
		}
	}
	keys := slices.Sorted(maps.Keys(connections))
	fmt.Printf("%d\n", keys[0])
}
