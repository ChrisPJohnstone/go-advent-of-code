package main

import (
	"bufio"
	"os"
	"slices"
)

func generateCombos(currLen int, maxLen int, curr []int) [][]int {
	output := [][]int{}
	if currLen == maxLen {
		subset := make([]int, len(curr))
		copy(subset, curr)
		output = append(output, subset)
		return output
	}
	nextLen := currLen + 1
	output = slices.Concat(output, generateCombos(nextLen, maxLen, curr))
	output = slices.Concat(output, generateCombos(nextLen, maxLen, append(curr, currLen)))
	return output
}

func combos(maxLen int) [][]int {
	return generateCombos(0, maxLen, nil)
}

func readData(filepath string) ([]string, error) {
	fd, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	scanner := bufio.NewScanner(fd)
	scanner.Split(bufio.ScanLines)
	var data []string
	for scanner.Scan() {
		data = append(data, scanner.Text())
	}
	return data, scanner.Err()
}
