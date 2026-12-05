package main

import (
	"math"
	"slices"
)

const numberOfColors = 6
const firstInstruction = 'r'

func Day2Part1(input string) int {
	sum := 0
	previousInstruction := firstInstruction
	for _, instruction := range input {
		sum += getDistanceFromInstruction(instruction, previousInstruction)
		previousInstruction = instruction
	}
	return sum
}

func getDistance(relativePosition int, previousRelativePosition int) int {
	return (relativePosition-previousRelativePosition+numberOfColors-1)%(numberOfColors) + 1
}

func getDistanceFromInstruction(instruction rune, previousInstruction rune) int {
	relativePosition := colorToRelativePosition(instruction)
	previousRelativePosition := colorToRelativePosition(previousInstruction)
	return getDistance(relativePosition, previousRelativePosition)
}

func colorToRelativePosition(instruction rune) int {
	switch instruction {
	case 'r':
		return 0
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	}
	return -1
}

func Day2Part2(input string) int {
	countByInstruction := stringToOccurences(input)
	sum := 0
	previousInstruction := firstInstruction
	availableInstructions := keysFromMap(countByInstruction)
	for len(availableInstructions) > 0 {
		maxDistance, maxDistanceInstruction := getMaxDistanceInstruction(availableInstructions, previousInstruction)
		sum += maxDistance + numberOfColors*(countByInstruction[maxDistanceInstruction]-1)
		previousInstruction = maxDistanceInstruction
		availableInstructions = slices.DeleteFunc(availableInstructions, func(availableInstruction rune) bool { return availableInstruction == maxDistanceInstruction })
	}
	return sum
}

func stringToOccurences(values string) map[rune]int {
	occurenceByValue := map[rune]int{}
	for _, value := range values {
		occurenceByValue[value] += 1
	}
	return occurenceByValue
}

func keysFromMap[T comparable, K any](theMap map[T]K) []T {
	keys := make([]T, 0, len(theMap))
	for key := range theMap {
		keys = append(keys, key)
	}
	return keys
}

func getMaxDistanceInstruction(instructions []rune, previousInstruction rune) (int, rune) {
	maxDistance := int(math.Inf(-1))
	var maxDistanceInstruction rune
	for _, instruction := range instructions {
		distance := getDistanceFromInstruction(instruction, previousInstruction)
		if distance > maxDistance {
			maxDistance = distance
			maxDistanceInstruction = instruction
		}
	}
	return maxDistance, maxDistanceInstruction
}
