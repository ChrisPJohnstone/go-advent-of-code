package main

import (
	"bufio"
	"os"
)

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
