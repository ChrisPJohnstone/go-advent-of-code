package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
)

type pos struct {
	x int
	y int
}

func posAt(xS string, yS string) (pos, error) {
	x, err := strconv.Atoi(xS)
	if err != nil {
		return pos{}, err
	}
	y, err := strconv.Atoi(yS)
	if err != nil {
		return pos{}, err
	}
	return pos{x: x, y: y}, nil
}

func posFrom(p pos, dXS string, dYS string) (pos, error) {
	dX, err := strconv.Atoi(dXS)
	if err != nil {
		return pos{}, err
	}
	dY, err := strconv.Atoi(dYS)
	if err != nil {
		return pos{}, err
	}
	return pos{x: p.x + dX, y: p.y + dY}, nil
}

func posBetween(p pos, q pos) pos {
	/* {10623 13546} & {10379 13888} = {10501 13717}
	x = (p.x + q.x) / 2 | 10623 + 10379 = 21002 / 2 = 10501
	y = (p.y + q.y) / 2 | 13546 + 13888 = 27434 / 2 = 13717
	*/
	x := (p.x + q.x) / 2
	y := (p.y + q.y) / 2
	return pos{x: x, y: y}
}

func parsePosition(known map[string]pos, s string) (string, pos, error) {
	ptrnAt := regexp.MustCompile(rgxAt)
	ptrnFrom := regexp.MustCompile(rgxFrom)
	ptrnBtwn := regexp.MustCompile(rgxBtwn)
	if ptrnAt.MatchString(s) {
		parts := ptrnAt.FindAllStringSubmatch(s, -1)
		p, err := posAt(parts[0][2], parts[0][3])
		if err != nil {
			return "", pos{}, err
		}
		return parts[0][1], p, nil
	}
	if ptrnFrom.MatchString(s) {
		parts := ptrnFrom.FindAllStringSubmatch(s, -1)
		dependsOn := parts[0][4]
		startP, ok := known[dependsOn]
		if !ok {
			return "", pos{}, nil
		}
		p, err := posFrom(startP, parts[0][2], parts[0][3])
		if err != nil {
			return "", pos{}, err
		}
		return parts[0][1], p, nil
	}
	if ptrnBtwn.MatchString(s) {
		parts := ptrnBtwn.FindAllStringSubmatch(s, -1)
		p1, ok := known[parts[0][2]]
		if !ok {
			return "", pos{}, nil
		}
		p2, ok := known[parts[0][3]]
		if !ok {
			return "", pos{}, nil
		}
		return parts[0][1], posBetween(p1, p2), nil
	}
	return "", pos{}, fmt.Errorf("can't parse instruction '%s'", s)
}

func findShovel(s []string) (pos, error) {
	positions := make(map[string]pos)
	var output pos
	found := false
	for !found {
		output, found = positions[target]
		for i, line := range s {
			id, p, err := parsePosition(positions, line)
			if err != nil {
				return pos{}, err
			}
			if id == "" {
				continue
			}
			positions[id] = p
			s = slices.Concat(s[:i], s[i+1:])
			break
		}
	}
	return output, nil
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
	p, err := findShovel(input)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%d,%d\n", p.x, p.y)
}
