package main

import (
	"bufio"
	"os"
	"strings"
)

func readData(filepath string) ([][][]string, error) {
	fd, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	scanner := bufio.NewScanner(fd)
	scanner.Split(bufio.ScanLines)
	output := make([][][]string, 0)
	curr := make([][]string, 0)
	for scanner.Scan() {
		line := strings.Split(scanner.Text(), "")
		if len(line) == 0 {
			output = append(output, curr)
			curr = make([][]string, 0)
			continue
		}
		curr = append(curr, line)
	}
	output = append(output, curr)
	return output, scanner.Err()
}
