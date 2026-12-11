package main

import (
	"strconv"
	"strings"
)

type Instruction interface {
	ComputeFixedCoordinates(instructionByLocation map[string]Instruction) (int, int)
}

type FixedInstruction struct {
	y int
	x int
}

func (fixed FixedInstruction) ComputeFixedCoordinates(instructionByLocation map[string]Instruction) (int, int) {
	return fixed.y, fixed.x
}

type RelativeInstruction struct {
	deltaY            int
	deltaX            int
	referenceLocation string
}

func (relative RelativeInstruction) ComputeFixedCoordinates(instructionByLocation map[string]Instruction) (int, int) {
	fixedReferenceInstruction := instructionByLocation[relative.referenceLocation]
	referenceY, referenceX := fixedReferenceInstruction.ComputeFixedCoordinates(instructionByLocation)
	return relative.deltaY + referenceY, relative.deltaX + referenceX
}

type BetweenInstruction struct {
	firstReferenceLocation  string
	secondReferenceLocation string
}

func (between BetweenInstruction) ComputeFixedCoordinates(instructionByLocation map[string]Instruction) (int, int) {
	firstFixedReferenceInstruction := instructionByLocation[between.firstReferenceLocation]
	secondFixedReferenceInstruction := instructionByLocation[between.secondReferenceLocation]
	firstReferenceY, firstReferenceX := firstFixedReferenceInstruction.ComputeFixedCoordinates(instructionByLocation)
	secondReferenceY, secondReferenceX := secondFixedReferenceInstruction.ComputeFixedCoordinates(instructionByLocation)
	return (firstReferenceY + secondReferenceY) / 2, (firstReferenceX + secondReferenceX) / 2
}

func Day7Part1(input []string) (int, int) {
	instructionByLocation := toInstructions(input)
	shovelInstruction := instructionByLocation["SHOVEL"]
	return shovelInstruction.ComputeFixedCoordinates(instructionByLocation)
}

func toInstructions(lines []string) map[string]Instruction {
	instructionByLocation := map[string]Instruction{}
	for _, line := range lines {
		location, instruction := toLocationAndInstruction(line)
		instructionByLocation[location] = instruction
	}
	return instructionByLocation
}

func toLocationAndInstruction(line string) (string, Instruction) {
	fields := strings.Fields(strings.TrimSpace(line))
	if len(fields) < 4 || fields[1] != "is" {
		panic("Wrong instruction")
	}

	name := fields[0]

	switch {
	case len(fields) == 4 && fields[2] == "at":
		coords := strings.Split(fields[3], ",")
		if len(coords) != 2 {
			panic("Wrong instruction")
		}

		y, okY := parseCoordinate(coords[0])
		x, okX := parseCoordinate(coords[1])
		if !okY || !okX {
			panic("Wrong instruction")
		}
		return name, FixedInstruction{y: y, x: x}

	case len(fields) == 5 && fields[3] == "from":
		deltas := strings.Split(fields[2], ",")
		if len(deltas) != 2 {
			panic("Wrong instruction")
		}

		deltaY, errorY := parseSignedCoordinate(deltas[0])
		deltaX, errorX := parseSignedCoordinate(deltas[1])
		if !errorY || !errorX {
			panic("Wrong instruction")
		}
		return name, RelativeInstruction{
			deltaY:            deltaY,
			deltaX:            deltaX,
			referenceLocation: fields[4],
		}

	case len(fields) == 6 &&
		fields[2] == "between" &&
		fields[4] == "and":
		return name, BetweenInstruction{
			firstReferenceLocation:  fields[3],
			secondReferenceLocation: fields[5],
		}
	}

	return "", nil
}

func parseCoordinate(s string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	return n, err == nil
}

func parseSignedCoordinate(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if len(s) < 2 || (s[0] != '+' && s[0] != '-') {
		return 0, false
	}
	return parseCoordinate(s)
}

