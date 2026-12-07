package main

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

type config struct {
	connections map[int][]int
	lights      []int
	sideLen     int
	corners     []int
	edges       []int
	inner       []int
}

func newConfig(s []string) (*config, error) {
	cfg := &config{connections: make(map[int][]int)}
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
			cfg.connections[l1] = append(cfg.connections[l1], l2)
			cfg.connections[l2] = append(cfg.connections[l2], l1)
		}
	}
	cfg.lights = slices.Sorted(maps.Keys(cfg.connections))
	cfg.sideLen = int(math.Sqrt(float64(len(cfg.lights))))
	for l, c := range cfg.connections {
		switch len(c) {
		case 2:
			cfg.corners = append(cfg.corners, l)
		case 3:
			cfg.edges = append(cfg.edges, l)
		case 4:
			cfg.inner = append(cfg.inner, l)
		default:
			return cfg, fmt.Errorf(
				"light %d has an invalid number of connections",
				l,
			)
		}
	}
	return cfg, nil
}
