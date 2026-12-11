package main

import (
	"adventofcode2026/src/utils"
	"strconv"
	"strings"
)

func Day8Part1(input []string) string {
	seed, start, length := toData(input)
	extendedSeed := seed
	currentIndex := 0
	currentWidth := 1
	for len(extendedSeed) < (start + length) {
		extension := extendedSeed[currentIndex : currentIndex+currentWidth]
		extendedSeed += utils.Reverse(extension)
		currentIndex++
		currentWidth++
	}
	return extendedSeed[start-1 : start+length-1]
}

func toData(input []string) (string, int, int) {
	seed := strings.TrimSpace(strings.Split(input[0], ":")[1])
	startString := strings.TrimSpace(strings.Split(input[1], ":")[1])
	start, errStart := strconv.Atoi(startString)
	if errStart != nil {
		panic("Could not read start")
	}
	lengthString := strings.TrimSpace(strings.Split(input[2], ":")[1])
	length, errLength := strconv.Atoi(lengthString)
	if errLength != nil {
		panic("Could not read length")
	}
	return seed, start, length
}

