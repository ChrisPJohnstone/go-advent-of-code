package main

const (
	target  = "SHOVEL"
	rgxAt   = `^([A-Z]+) is at ([0-9]+),([0-9]+)$`
	rgxFrom = `^([A-Z]+) is ([-+][0-9]+),([-+][0-9]+) from ([A-Z]+)$`
	rgxBtwn = `^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)$`
)
