package main

import (
	"bufio"
	"os"
	"strings"
)

func readData(filepath string) ([][]string, error) {
	fd, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	scanner := bufio.NewScanner(fd)
	scanner.Split(bufio.ScanLines)
	var data [][]string
	for scanner.Scan() {
		data = append(data, strings.Split(scanner.Text(), ""))
	}
	return data, scanner.Err()
}
