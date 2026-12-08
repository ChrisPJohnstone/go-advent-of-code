package main

import (
	"bufio"
	"os"
)

func reverseString(s string) string {
	lenS := len(s)
	bldr := make([]rune, lenS)
	for i, r := range s {
		bldr[lenS-i-1] = r
	}
	return string(bldr)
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
