package main

import (
	"fmt"
	"math"
	"slices"
)

type config struct {
	paths    []pos
	robots   []pos
	shelters []pos
	cache    map[pos]map[pos]int // shelter, pos, pathLen
}

func newConfig(input [][]string) *config {
	cfg := &config{cache: make(map[pos]map[pos]int)}
	for y, line := range input {
		for x, char := range line {
			switch char {
			case charPath:
				cfg.paths = append(cfg.paths, pos{x: x, y: y})
			case charRobot:
				cfg.robots = append(cfg.robots, pos{x: x, y: y})
			case charShelter:
				p := pos{x: x, y: y}
				cfg.shelters = append(cfg.shelters, p)
				cfg.cache[p] = make(map[pos]int)
			}
		}
	}
	return cfg
}

func (cfg *config) path(p pos, shelter pos) (int, error) {
	cache := cfg.cache[shelter]
	n, cached := cache[p]
	if cached {
		return n, nil
	}
	directions := [4]pos{
		{x: p.x, y: p.y - 1}, // up
		{x: p.x, y: p.y + 1}, // down
		{x: p.x - 1, y: p.y}, // left
		{x: p.x + 1, y: p.y}, // right
	}
	results := make([]int, 0)
	for _, new := range directions {
		if new == shelter {
			cache[p] = 1
			return 1, nil
		}
		if !slices.Contains(cfg.paths, new) {
			continue
		}
		i := slices.Index(cfg.paths, new)
		cfg.paths = slices.Delete(cfg.paths, i, i+1)
		dist, err := cfg.path(new, shelter)
		if err != nil {
			continue
		}
		results = append(results, dist)
	}
	if len(results) == 0 {
		return 0, fmt.Errorf("no path from %v to %d", p, shelter)
	}
	shortest := math.MaxInt
	for _, result := range results {
		if result < shortest {
			shortest = result
		}
	}
	cache[p] = shortest + 1
	return cache[p], nil
}

func (cfg *config) movesToShelter() (int, error) {
	var counter int
	for _, robot := range cfg.robots {
		for sIdx, shelter := range cfg.shelters {
			dist, err := cfg.path(robot, shelter)
			if err != nil {
				continue
			}
			counter += dist
			cfg.shelters = slices.Delete(cfg.shelters, sIdx, sIdx+1)
			break
		}
	}
	return counter, nil
}
