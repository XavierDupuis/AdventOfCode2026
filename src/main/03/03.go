package main

const tree = '#'

func Day3Part1(input []string) int {
	squareCount := 0
	for y, line := range input {
		for x, location := range line {
			if location == tree {
				squareCount += GetSquareCountAt(input, y, x)
			}
		}
	}
	return squareCount
}

func GetSquareCountAt(forest []string, y int, topLeftX int) int {
	xOfTreesOnRestOfLine := GetTreesXOnRestOfLine(forest, y, topLeftX)
	sum := 0
	for _, topRightX := range xOfTreesOnRestOfLine {
		if IsSquareOfTrees(forest, y, topLeftX, topRightX) {
			sum += 1
		}
	}

	return sum
}

func GetTreesXOnRestOfLine(forest []string, y int, afterX int) []int {
	maxX := len(forest[0]) - 1
	xOfTreesOnRestOfLine := []int{}
	for possibleTreeX := afterX + 1; possibleTreeX <= maxX; possibleTreeX++ {
		location := At(forest, y, possibleTreeX)
		if location == tree {
			xOfTreesOnRestOfLine = append(xOfTreesOnRestOfLine, possibleTreeX)
		}
	}
	return xOfTreesOnRestOfLine
}

func IsSquareOfTrees(forest []string, topY int, leftX int, rightX int) bool {
	bottomY := topY + (rightX - leftX)
	maxY := len(forest) - 1
	if bottomY > maxY {
		return false
	}
	hasTreeBottomLeft := At(forest, bottomY, leftX) == tree
	if !hasTreeBottomLeft {
		return false
	}

	hasTreeBottomRight := At(forest, bottomY, rightX) == tree
	return hasTreeBottomRight
}

func At(grid []string, y int, x int) rune {
	return []rune(grid[y])[x]
}

func InBounds(grid []string, y int, x int) bool {
	maxY := len(grid) - 1
	maxX := len(grid[0]) - 1
	return y >= 0 && y <= maxY && x >= 0 && x <= maxX
}

func Day3Part2(input []string) int {
	squareCount := 0
	for y, line := range input {
		for x, location := range line {
			if location == tree {
				squareCount += GetLooseSquareCountAt(input, y, x)
			}
		}
	}
	return squareCount
}

type Position struct {
	y int
	x int
}

type Vector struct {
	y int
	x int
}

func Difference(from Position, to Position) Vector {
	return Vector{y: to.y - from.y, x: to.x - from.x}
}

func GoTowards(from Position, towards Vector) Vector {
	return Vector{y: from.y + towards.y, x: from.x + towards.x}
}

func Rotate90DegreesClockwise(vector Vector) Vector {
	return Vector{y: vector.x, x: -vector.y}
}

func GetLooseSquareCountAt(forest []string, y int, topLeftX int) int {
	positionOfTreesInRestOfForest := GetTreesPositionInRestOfForest(forest, y, topLeftX)
	sum := 0
	for _, secondTreePosition := range positionOfTreesInRestOfForest {
		if IsLooseSquareOfTrees(forest, Position{y: y, x: topLeftX}, secondTreePosition) {
			sum += 1
		}
	}

	return sum
}

func GetTreesPositionInRestOfForest(forest []string, atOrAfterY int, afterX int) []Position {
	maxY := len(forest) - 1
	maxX := len(forest[0]) - 1
	positionOfTreesInRestOfForest := []Position{}
	for possibleTreeY := atOrAfterY; possibleTreeY <= maxY; possibleTreeY++ {
		for possibleTreeX := afterX + 1; possibleTreeX <= maxX; possibleTreeX++ {
			location := At(forest, possibleTreeY, possibleTreeX)
			if location == tree {
				positionOfTreesInRestOfForest = append(positionOfTreesInRestOfForest, Position{y: possibleTreeY, x: possibleTreeX})
			}
		}
	}
	return positionOfTreesInRestOfForest
}

func IsLooseSquareOfTrees(forest []string, first Position, second Position) bool {
	firstTowardsSecond := Difference(first, second)
	towardsOthers := Rotate90DegreesClockwise(firstTowardsSecond)
	third := GoTowards(first, towardsOthers)
	fourth := GoTowards(second, towardsOthers)

	if !InBounds(forest, third.y, third.x) {
		return false
	}

	if !InBounds(forest, fourth.y, fourth.x) {
		return false
	}

	hasThirdTree := At(forest, third.y, third.x) == tree
	if !hasThirdTree {
		return false
	}

	hasFourthTree := At(forest, fourth.y, fourth.x) == tree
	return hasFourthTree
}
