package main

import (
	"adventofcode2026/src/utils"
	"slices"
	"strings"
)

const illegibleInstruction = '?'

func Day4Part1(input []string) int {
	sum := 0
	for _, barcode := range input {
		sum += GetInstructionCount(barcode)
	}
	return sum
}

func GetInstructionCount(barcode string) int {
	for possibleInstructionCount := 1; possibleInstructionCount < len(barcode); possibleInstructionCount++ {
		barcodeParts := splitAfterN(barcode, possibleInstructionCount)
		if arePartsEquivalent(barcodeParts) {
			return possibleInstructionCount
		}
	}
	return len(barcode)
}

func arePartsEquivalent(parts []string) bool {
	for index := range len(parts[0]) {
		sameIndexInstructions := utils.Map(parts, func(part string) rune {
			if index >= len(part) {
				return illegibleInstruction
			}
			return rune(part[index])
		})
		sameIndexLegibleInstructions := utils.Filter(sameIndexInstructions, func(instruction rune) bool { return instruction != illegibleInstruction })
		if len(sameIndexLegibleInstructions) != 0 {
			firstPartFirstInstruction := sameIndexLegibleInstructions[0]
			if slices.ContainsFunc(sameIndexLegibleInstructions, func(instruction rune) bool { return instruction != firstPartFirstInstruction }) {
				return false
			}
		}
	}
	return true
}

func splitAfterN(value string, n int) []string {
	parts := []string{}
	runes := []rune(value)
	for current := 0; current < len(runes); current += n {
		end := min(current+n, len(runes))
		parts = append(parts, string(runes[current:end]))
	}
	return parts
}

func Day4Part2(input []string) int {
	barcode := strings.Join(input, "")
	return GetInstructionCount(barcode)
}
