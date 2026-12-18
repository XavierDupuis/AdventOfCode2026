package main

import (
	"adventofcode2026/src/utils"
	"container/heap"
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

type RobotsMove struct {
	step        int
	positions   [][2]int
	instruction Instruction
	from        *RobotsMove
}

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
	heuristic := func(move RobotMove) int { return move.step }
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

func minRobotPathToShelter(robotPosition [2]int, region Region, heuristic func(move RobotMove) int) []Instruction {
	return toInstructions(finalRobotMoveToShelter(robotPosition, region, heuristic))
}

func finalRobotMoveToShelter(robotPosition [2]int, region Region, heuristic func(move RobotMove) int) RobotMove {
	maxY := len(region)
	maxX := len(region[0])

	seenPositions := map[[2]int]bool{}
	movesToExplore := []RobotMove{{step: 0, position: robotPosition}}
	for len(movesToExplore) > 0 {
		nextIndex := utils.MinIndexFunc(movesToExplore, func(first RobotMove, second RobotMove) int { return heuristic(first) - heuristic(second) })
		nextMove := movesToExplore[nextIndex]
		y := nextMove.position[0]
		x := nextMove.position[1]
		if region[y][x] == Shelter {
			return nextMove
		}
		movesToExplore = utils.Without(movesToExplore, nextIndex)
		movesToExplore = append(movesToExplore, nextPossibleRobotMoves(nextMove, region, seenPositions, maxY, maxX)...)
		seenPositions[nextMove.position] = true
	}

	panic("No path to shelter")
}

func toInstructions(move RobotMove) []Instruction {
	if move.from == nil {
		return []Instruction{}
	}
	return append(toInstructions(*move.from), move.instruction)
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

func Day10Part2(input []string) int {
	regions := toRegions(input)
	regionsFewestInstructionCount := utils.Map(regions, func(region Region) int { return toFewestCombinedInstructionCount(region) })
	return utils.Reduce(regionsFewestInstructionCount, func(count int, acc int) int { return acc * count }, 1)
}

func toFewestCombinedInstructionCount(region Region) int {
	robotsPositions := toRobotPositions(region)
	heuristic1 := func(move RobotMove) int { return move.step }
	heuristic2 := func(move RobotsMove) int {
		return move.step + MaxDistance(move.positions, region, heuristic1)
	}
	robotsFewestInstructions := minRobotsPathToShelter(robotsPositions, region, heuristic2)
	robotsFewestInstructionCount := len(robotsFewestInstructions)
	return robotsFewestInstructionCount
}

func MaxDistance(robotsPositions [][2]int, region Region, heuristic func(move RobotMove) int) int {
	max := 0
	for i := range robotsPositions {
		distance := len(minRobotPathToShelter(robotsPositions[i], region, heuristic))
		if distance > max {
			max = distance
		}
	}
	return max
}

type moveItem struct {
	move     RobotsMove
	priority int
}

type moveHeap []moveItem

func (h moveHeap) Len() int { return len(h) }

func (h moveHeap) Less(i, j int) bool {
	return h[i].priority < h[j].priority
}

func (h moveHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *moveHeap) Push(x any) {
	*h = append(*h, x.(moveItem))
}

func (h *moveHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

func minRobotsPathToShelter(robotPositions [][2]int, region Region, heuristic func(move RobotsMove) int) []Instruction {
	maxY := len(region)
	maxX := len(region[0])

	seenPositions := map[string]bool{}
	movesToExplore := &moveHeap{}
	heap.Init(movesToExplore)

	start := RobotsMove{step: 0, positions: [][2]int(robotPositions)}
	heap.Push(movesToExplore, moveItem{
		move:     start,
		priority: heuristic(start),
	})

	explored := 0
	for movesToExplore.Len() > 0 {
		item := heap.Pop(movesToExplore).(moveItem)
		nextMove := item.move
		explored++

		if areAllOnShelters(region, [][2]int(nextMove.positions)) {
			fmt.Println("EXPLORED : " + fmt.Sprintf("%d", explored))
			return toInstructions2(nextMove)
		}

		newMoves := nextPossibleRobotsMoves(
			nextMove, region, seenPositions, maxY, maxX,
		)
		seenPositions[fmt.Sprint(nextMove.positions)] = true

		for _, move := range newMoves {
			heap.Push(movesToExplore, moveItem{
				move:     move,
				priority: heuristic(move),
			})
		}
	}

	return []Instruction{}
}

func nextPossibleRobotsMoves(move RobotsMove, region Region, seenPositions map[string]bool, maxY int, maxX int) []RobotsMove {
	moves := []RobotsMove{}
	for _, instruction := range []Instruction{Up, Down, Left, Right} {
		theInstructionPositions := utils.Map(move.positions, func(positiom [2]int) [2]int {
			return coerceInstructionPosition(instruction, region, positiom, maxY, maxX)
		})
		if !(seenPositions[fmt.Sprint(theInstructionPositions)]) {
			moves = append(moves, RobotsMove{step: move.step + 1, positions: theInstructionPositions, instruction: instruction, from: &move})
		}
	}

	return moves
}

func coerceInstructionPosition(instruction Instruction, region Region, position [2]int, maxY int, maxX int) [2]int {
	y := position[0]
	x := position[1]
	isValidInstructionPosition, theInstructionPosition := validInstructionPosition(instruction, y, x, maxY, maxX)
	if !isValidInstructionPosition || region[theInstructionPosition[0]][theInstructionPosition[1]] == Crystal {
		return position
	}
	return theInstructionPosition
}

func toInstructions2(move RobotsMove) []Instruction {
	if move.from == nil {
		return []Instruction{}
	}
	return append(toInstructions2(*move.from), move.instruction)
}

func areAllOnShelters(region Region, positions [][2]int) bool {
	return utils.All(positions, func(position [2]int) bool { return region[position[0]][position[1]] == Shelter })
}
