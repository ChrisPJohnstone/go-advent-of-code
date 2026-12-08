package main

import (
	"errors"
	"fmt"
	"maps"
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

func posBetweenLR(l pos, r pos) pos {
	/* {10379 13888} & {10623 13546} = {10501 13717}
	   x = (p.x + q.x) / 2 | 10623 + 10379 = 21002 / 2 = 10501
	   y = (p.y + q.y) / 2 | 13546 + 13888 = 27434 / 2 = 13717
	*/
	x := (l.x + r.x) / 2
	y := (l.y + r.y) / 2
	return pos{x: x, y: y}
}

func posBetweenML(m pos, l pos) pos {
	/* {10501 13717} & {10379 13888} = {10623 13546}
	   dX = r.x - m.x  | 10379 - 10501 = -122
	   x  = m.x - dX   | 10501 - -122  = 10623
	   dY = r.y - m.y  | 13888 - 13717 = 171
	   y  = m.y - dY   | 13717 - 171   = 13546
	*/
	x := l.x + l.x - m.x
	y := l.y + l.y - m.y
	return pos{x: x, y: y}
}

func posBetweenMR(m pos, r pos) pos {
	/* {10501 13717} & {10623 13546} = {10379 13888}
	   x  = m.x + m.x - l.x | 10501 + 10501 - 10623 = 10379
	   y  = m.y + m.y - l.y | 13717 + 13717 - 13546 = 13888
	*/
	x := m.x + m.x - r.x
	y := m.y + m.y - r.y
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
		id := parts[0][1]
		mid, midKnown := known[id]
		left, leftKnown := known[parts[0][2]]
		right, rightKnown := known[parts[0][3]]
		if leftKnown && rightKnown {
			return id, posBetweenLR(left, right), nil
		}
		if midKnown && leftKnown {
			fmt.Printf("ML %v %v\n", mid, left)
			return id, posBetweenML(mid, left), nil
		}
		if midKnown && rightKnown {
			fmt.Printf("MR %v %v\n", mid, right)
			return id, posBetweenMR(mid, right), nil
		}
		return "", pos{}, nil
	}
	return "", pos{}, fmt.Errorf("can't parse instruction '%s'", s)
}

func findX(s []string) (pos, error) {
	positions := make(map[string]pos)
	found := false
	for !found {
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
		if len(positions) == 226 {
			fmt.Printf("%v\n", slices.Sorted(maps.Keys(positions)))
			for _, line := range s {
				fmt.Printf("%s\n", line)
			}
			break
		}
	}
	return pos{}, nil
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
	p, err := findX(input)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%d,%d\n", p.x, p.y)
}
