package main

import (
	"fmt"
	"slices"
)

type config struct {
	maxY    int
	maxX    int
	grid    [][]string
	damaged []pos
}

func newConfig(input [][]string) *config {
	cfg := &config{
		maxY:    len(input),
		maxX:    len(input[0]),
		grid:    input,
		damaged: make([]pos, 0),
	}
	for y, line := range input {
		for x, char := range line {
			if char == charDamaged {
				cfg.damaged = append(cfg.damaged, pos{x: x, y: y})
			}
		}
	}
	return cfg
}

func (cfg *config) isInBounds(p pos) bool {
	if p.x < 0 || p.x >= cfg.maxX {
		return false
	}
	if p.y < 0 || p.y >= cfg.maxY {
		return false
	}
	return true
}

func (cfg *config) newCharPossible(connections []int) (string, error) {
	if connections[0] > 0 {
		if connections[1] > 0 {
			return charVertical, nil
		} else if connections[2] > 0 {
			return charBR, nil
		} else if connections[3] > 0 {
			return charBL, nil
		}
	}
	if connections[1] > 0 {
		if connections[2] > 0 {
			return charTR, nil
		} else if connections[3] > 0 {
			return charTL, nil
		}
	}
	if connections[2] > 0 && connections[3] > 0 {
		return charHorizontal, nil
	}
	return "", fmt.Errorf("unknown connections %v", connections)
}

func (cfg *config) newCharConfirmed(connections []int) (string, error) {
	if connections[0] == 2 {
		if connections[1] == 2 {
			return charVertical, nil
		} else if connections[2] == 2 {
			return charBR, nil
		} else if connections[3] == 2 {
			return charBL, nil
		}
	}
	if connections[1] == 2 {
		if connections[2] == 2 {
			return charTR, nil
		} else if connections[3] == 2 {
			return charTL, nil
		}
	}
	if connections[2] == 2 && connections[3] == 2 {
		return charHorizontal, nil
	}
	return "", fmt.Errorf("unknown connections %v", connections)
}

func (cfg *config) tryFixDamage(p pos) error {
	directions := [4]pos{
		{x: p.x, y: p.y - 1}, // up
		{x: p.x, y: p.y + 1}, // down
		{x: p.x - 1, y: p.y}, // left
		{x: p.x + 1, y: p.y}, // right
	}
	/* Values
	   0 - can't connect
	   1 - connection possible (damaged trace)
	   2 - DEFINITE connection
	*/
	connections := make([]int, 4)
	possibleConnections := 0
	confirmedConnections := 0
	for i, direction := range directions {
		if confirmedConnections == 2 {
			break
		}
		if !cfg.isInBounds(direction) {
			connections[i] = 0
			continue
		}
		char := cfg.grid[direction.y][direction.x]
		switch char {
		case charObstruction:
			connections[i] = 0
		case charDamaged:
			possibleConnections += 1
			connections[i] = 1
		case charVertical:
			if i <= 1 {
				confirmedConnections += 1
				connections[i] = 2
			} else {
				connections[i] = 0
			}
		case charHorizontal:
			if i >= 2 {
				confirmedConnections += 1
				connections[i] = 2
			} else {
				connections[i] = 0
			}
		case charTL:
			if i == 0 || i == 2 {
				confirmedConnections += 1
				connections[i] = 2
			} else {
				connections[i] = 0
			}
		case charTR:
			if i == 0 || i == 3 {
				confirmedConnections += 1
				connections[i] = 2
			} else {
				connections[i] = 0
			}
		case charBL:
			if i == 1 || i == 2 {
				confirmedConnections += 1
				connections[i] = 2
			} else {
				connections[i] = 0
			}
		case charBR:
			if i == 1 || i == 3 {
				confirmedConnections += 1
				connections[i] = 2
			} else {
				connections[i] = 0
			}
		default:
			return fmt.Errorf("unknown char %s", char)
		}
	}
	var newChar string
	if confirmedConnections == 2 {
		var err error
		newChar, err = cfg.newCharConfirmed(connections)
		if err != nil {
			return err
		}
	} else if confirmedConnections+possibleConnections == 2 {
		var err error
		newChar, err = cfg.newCharPossible(connections)
		if err != nil {
			return err
		}
	} else {
		return fmt.Errorf("invalid connections %v", connections)
	}
	cfg.grid[p.y][p.x] = newChar
	i := slices.Index(cfg.damaged, p)
	cfg.damaged = slices.Delete(cfg.damaged, i, i+1)
	return nil
}
