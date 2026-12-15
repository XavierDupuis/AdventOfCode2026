package main

import (
	"adventofcode2026/src/utils"
	"fmt"
)

type Tile rune

const (
	Path    Tile = '.'
	Crystal Tile = '#'
	Robot   Tile = '@'
	Shelter Tile = 'S'
)

type Instruction rune

const (
	Up    Instruction = 'U'
	Down  Instruction = 'D'
	Left  Instruction = 'L'
	Right Instruction = 'R'
)

type Region [][]Tile

type RobotMove struct {
	step        int
	position    [2]int
	instruction Instruction
	from        *RobotMove
}

type RobotPath []RobotMove

func Day10Part1(input []string) int {
	regions := toRegions(input)
	regionsFewestInstructionCount := utils.Map(regions, func(region Region) int { return toFewestInstructionCount(region) })
	return utils.Reduce(regionsFewestInstructionCount, func(count int, acc int) int { return acc * count }, 1)
}

func toRegions(lines []string) []Region {
	regions := []Region{}
	currentRegion := [][]Tile{}
	for _, line := range lines {
		if len(line) == 0 {
			regions = append(regions, currentRegion)
			currentRegion = [][]Tile{}
		} else {
			currentRegion = append(currentRegion, []Tile(line))
		}
	}
	regions = append(regions, currentRegion)
	return regions
}

func toFewestInstructionCount(region Region) int {
	robotsPositions := toRobotPositions(region)
	heuristic := func(first RobotMove, second RobotMove) int { return second.step - first.step }
	robotsFewestInstructionCount := utils.Map(robotsPositions, func(robotPosition [2]int) int { return len(minRobotPathToShelter(robotPosition, region, heuristic)) })
	return utils.Reduce(robotsFewestInstructionCount, func(count int, acc int) int { return acc + count }, 0)
}

func toRobotPositions(region Region) [][2]int {
	robotPositions := [][2]int{}
	for y, line := range region {
		for x, tile := range line {
			if tile == Robot {
				robotPositions = append(robotPositions, [2]int{y, x})
			}
		}
	}
	return robotPositions
}

func minRobotPathToShelter(robotPosition [2]int, region Region, heuristic func(first RobotMove, second RobotMove) int) []Instruction {
	maxY := len(region)
	maxX := len(region[0])

	seenPositions := map[[2]int]bool{}
	movesToExplore := []RobotMove{{step: 0, position: robotPosition}}
	for len(movesToExplore) > 0 {
		nextIndex := utils.MinIndexFunc(movesToExplore, heuristic)
		nextMove := movesToExplore[nextIndex]
		y := nextMove.position[0]
		x := nextMove.position[1]
		if region[y][x] == Shelter {
			return toInstructions(nextMove)
		}
		movesToExplore = utils.Without(movesToExplore, nextIndex)
		movesToExplore = append(movesToExplore, nextPossibleRobotMoves(nextMove, region, seenPositions, maxY, maxX)...)
		seenPositions[nextMove.position] = true
	}

	return []Instruction{}
}

func toInstructions(move RobotMove) []Instruction {
	if move.from == nil {
		return []Instruction{}
	}
	return append([]Instruction{move.instruction}, toInstructions(*move.from)...)
}

func nextPossibleRobotMoves(move RobotMove, region Region, seenPositions map[[2]int]bool, maxY int, maxX int) []RobotMove {
	y := move.position[0]
	x := move.position[1]
	moves := []RobotMove{}
	for _, instruction := range []Instruction{Up, Down, Left, Right} {
		isValidInstructionPosition, theInstructionPosition := validInstructionPosition(instruction, y, x, maxY, maxX)
		instructionY := theInstructionPosition[0]
		instructionX := theInstructionPosition[1]
		if isValidInstructionPosition && region[instructionY][instructionX] != Crystal && !seenPositions[theInstructionPosition] {
			moves = append(moves, RobotMove{step: move.step + 1, position: theInstructionPosition, instruction: instruction, from: &move})
		}
	}

	return moves
}

func validInstructionPosition(instruction Instruction, y int, x int, maxY int, maxX int) (bool, [2]int) {
	relativePosition := instructionRelativePosition(instruction)
	relativeY := relativePosition[0]
	relativeX := relativePosition[1]

	instructionY := int16(y) + relativeY
	instructionX := int16(x) + relativeX

	if !isValidTilePosition(instructionY, instructionX, maxY, maxX) {
		return false, [2]int{-1, -1}
	}
	return true, [2]int{int(instructionY), int(instructionX)}
}

func isValidTilePosition(y int16, x int16, maxY int, maxX int) bool {
	if y < 0 || y >= int16(maxY) {
		return false
	}
	if x < 0 || x >= int16(maxX) {
		return false
	}
	return true
}

func instructionRelativePosition(instruction Instruction) [2]int16 {
	switch instruction {
	case Up:
		return [2]int16{-1, 0}
	case Down:
		return [2]int16{1, 0}
	case Left:
		return [2]int16{0, -1}
	case Right:
		return [2]int16{0, 1}
	}
	panic("Unknown instruction" + fmt.Sprintf("%c", instruction))
}
