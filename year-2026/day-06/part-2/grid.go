package main

import "slices"

func newGrid(sideLen int) [][]int {
	g := make([][]int, sideLen)
	for i := range g {
		g[i] = make([]int, sideLen)
	}
	return g
}

func findBorder(connections map[int][]int, corners []int, edges []int) []int {
	c1 := corners[0]
	curr := connections[c1][0]
	edge := []int{c1, curr}
	accepted := slices.Concat(corners, edges)
	limit := len(edges) + len(corners)
	for len(edge) < limit {
		connections := connections[curr]
		for _, c := range connections {
			if slices.Contains(edge, c) || !slices.Contains(accepted, c) {
				continue
			}
			curr = c
			edge = append(edge, curr)
			break
		}
	}
	return edge
}

func fillBorder(g [][]int, border []int) [][]int {
	i := 0
	x := 0
	y := 0
	for dir := range 4 {
		for range len(g) - 1 {
			g[y][x] = border[i]
			i++
			switch dir {
			case 0: // right
				x = x + 1
			case 1: // down
				y = y + 1
			case 2: // left
				x = x - 1
			case 3: // right
				y = y - 1
			}
		}
	}
	return g
}

func drawGrid(cfg *config) [][]int {
	g := newGrid(cfg.sideLen)
	border := findBorder(cfg.connections, cfg.corners, cfg.edges)
	g = fillBorder(g, border)
	remaining := slices.Clone(cfg.inner)
	for y := 1; y < cfg.sideLen-1; y++ {
		for x := 1; x < cfg.sideLen-1; x++ {
			for i, l := range remaining {
				check := cfg.connections[l]
				if !slices.Contains(check, g[y-1][x]) { // up
					continue
				}
				if !slices.Contains(check, g[y][x-1]) { // left
					continue
				}
				remaining = slices.Concat(remaining[:i], remaining[i+1:])
				g[y][x] = l
			}
		}
	}
	return g
}

// Rotates 90 degrees right
// Top row becomes rightmost column, secon row is second rightmost etc.
func rotateGrid(g [][]int, sideLen int) [][]int {
	output := newGrid(sideLen)
	for y, line := range g {
		for x, l := range line {
			output[x][sideLen-y-1] = l
		}
	}
	return output
}

func flipGrid(g [][]int, sideLen int) [][]int {
	output := newGrid(sideLen)
	for y := range sideLen {
		output[y] = g[sideLen-y-1]
	}
	return output
}
