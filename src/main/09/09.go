package main

import (
	"adventofcode2026/src/utils"
	"fmt"
)

func Day9Part1(input []string) int {
	mainboard := buildMainboard(input)
	inferedMainboard := inferMainboard(mainboard)
	return mainboardToMicroseconds(inferedMainboard)
}

type Tile rune
type Board [][]Tile

const (
	Obstruction  Tile = '#'
	Damaged      Tile = '.'
	Vertical     Tile = '|'
	Horizontal   Tile = '-'
	DownAndRight Tile = 'F'
	DownAndLeft  Tile = '7'
	UpAndRight   Tile = 'L'
	UpAndLeft    Tile = 'J'
)

func buildMainboard(input []string) Board {
	mainboard := Board{}
	for _, line := range input {
		tileLine := []Tile{}
		for _, tile := range line {
			tileLine = append(tileLine, Tile(tile))
		}
		mainboard = append(mainboard, tileLine)
	}
	return mainboard
}

func inferMainboard(mainboard Board) Board {
	toInfer := [][2]int{}
	for row, line := range mainboard {
		for col := range line {
			mainboard, toInfer = inferTile(mainboard, row, col, toInfer)
		}
	}
	for len(toInfer) > 0 {
		next := toInfer[0]
		nextRow := next[0]
		nextCol := next[1]
		toInfer = utils.Without(toInfer, 0)
		mainboard, toInfer = inferTile(mainboard, nextRow, nextCol, toInfer)
	}
	return mainboard
}

func inferTile(mainboard Board, row int, col int, toInfer [][2]int) (Board, [][2]int) {
	tile := mainboard[row][col]
	if tile != Damaged {
		return mainboard, toInfer
	}
	hasInferedTile, inferedTile := tileNeigboorRelationsOf(mainboard, row, col).GetInferedTile()
	if !hasInferedTile {
		return mainboard, toInfer
	}
	mainboard[row][col] = inferedTile
	toInfer = append(toInfer, validNeigboorPositions(row, col, len(mainboard), len(mainboard[0]))...)
	return mainboard, toInfer
}

type NeigboorDirection int

const (
	Above NeigboorDirection = iota
	Below
	Left
	Right
)

type NeigboorConnection int

const (
	Connect NeigboorConnection = iota
	DontConnect
	Unknown
)

type TileNeigboorRelations struct {
	above NeigboorConnection
	below NeigboorConnection
	left  NeigboorConnection
	right NeigboorConnection
}

func (tnr TileNeigboorRelations) GetInferedTile() (bool, Tile) {
	knowns := []bool{tnr.above != Unknown, tnr.below != Unknown, tnr.left != Unknown, tnr.right != Unknown}
	knownsCount := countPredicates(knowns)
	if knownsCount < 2 {
		return false, -1
	}
	switch {
	case (tnr.above == DontConnect && tnr.left == DontConnect) || (tnr.right == Connect && tnr.below == Connect):
		return true, DownAndRight
	case (tnr.above == DontConnect && tnr.right == DontConnect) || (tnr.left == Connect && tnr.below == Connect):
		return true, DownAndLeft
	case (tnr.below == DontConnect && tnr.left == DontConnect) || (tnr.right == Connect && tnr.above == Connect):
		return true, UpAndRight
	case (tnr.below == DontConnect && tnr.right == DontConnect) || (tnr.left == Connect && tnr.above == Connect):
		return true, UpAndLeft
	case (tnr.below == DontConnect && tnr.above == DontConnect) || (tnr.right == Connect && tnr.left == Connect):
		return true, Horizontal
	case (tnr.left == DontConnect && tnr.right == DontConnect) || (tnr.below == Connect && tnr.above == Connect):
		return true, Vertical
	}
	return false, -1
}

func countPredicates(predicates []bool) int {
	return utils.Reduce(predicates, func(known bool, current int) int {
		if known {
			return current + 1
		} else {
			return current
		}
	}, 0)
}

func tileNeigboorRelationsOf(mainboard Board, row int, col int) TileNeigboorRelations {
	maxRow := len(mainboard)
	maxCol := len(mainboard[0])
	above := getNeighboorConnection(Above, mainboard, row, col, maxRow, maxCol)
	below := getNeighboorConnection(Below, mainboard, row, col, maxRow, maxCol)
	left := getNeighboorConnection(Left, mainboard, row, col, maxRow, maxCol)
	right := getNeighboorConnection(Right, mainboard, row, col, maxRow, maxCol)
	return TileNeigboorRelations{above: above, below: below, left: left, right: right}
}

func getNeighboorConnection(neigboorDirection NeigboorDirection, mainboard Board, row int, col int, maxRow int, maxCol int) NeigboorConnection {
	isValidNeighboor, neigboorPosition := validNeigboorPosition(neigboorDirection, row, col, maxRow, maxCol)
	if !isValidNeighboor {
		return DontConnect
	}
	neigboorRow := neigboorPosition[0]
	neigboorCol := neigboorPosition[1]
	neighboorTile := tileAt(mainboard, neigboorRow, neigboorCol)
	return getConnectionFromNeigboorTile(neighboorTile, neigboorDirection)
}

func getConnectionFromNeigboorTile(neighboorTile Tile, neigboorDirection NeigboorDirection) NeigboorConnection {
	switch neighboorTile {
	case Vertical:
		if neigboorDirection == Above || neigboorDirection == Below {
			return Connect
		}
		return DontConnect
	case Horizontal:
		if neigboorDirection == Left || neigboorDirection == Right {
			return Connect
		}
		return DontConnect
	case DownAndRight:
		if neigboorDirection == Above || neigboorDirection == Left {
			return Connect
		}
		return DontConnect
	case DownAndLeft:
		if neigboorDirection == Above || neigboorDirection == Right {
			return Connect
		}
		return DontConnect
	case UpAndRight:
		if neigboorDirection == Below || neigboorDirection == Left {
			return Connect
		}
		return DontConnect
	case UpAndLeft:
		if neigboorDirection == Below || neigboorDirection == Right {
			return Connect
		}
		return DontConnect
	case Obstruction:
		return DontConnect
	case Damaged:
		return Unknown
	}
	panic("Unrecognized tile : " + string(neighboorTile))
}

func validNeigboorPosition(neigboorDirection NeigboorDirection, row int, col int, maxCol int, maxRow int) (bool, [2]int) {
	relativePosition := neigboorRelativePosition(neigboorDirection)
	relativeRow := relativePosition[0]
	relativeCol := relativePosition[1]

	neighboorRow := int16(row) + relativeRow
	neighboorCol := int16(col) + relativeCol

	if !isValidTilePosition(neighboorRow, neighboorCol, maxRow, maxCol) {
		return false, [2]int{-1, -1}
	}
	return true, [2]int{int(neighboorRow), int(neighboorCol)}
}

func isValidTilePosition(row int16, col int16, maxRow int, maxCol int) bool {
	if row < 0 || row >= int16(maxRow) {
		return false
	}
	if col < 0 || col >= int16(maxCol) {
		return false
	}
	return true
}

func validNeigboorPositions(row int, col int, maxRow int, maxCol int) [][2]int {
	neigboorPositions := [][2]int{}
	for _, neigboorDirection := range []NeigboorDirection{Above, Below, Left, Right} {
		isValidNeighboorPosition, theNeighboorPosition := validNeigboorPosition(neigboorDirection, row, col, maxRow, maxCol)
		if isValidNeighboorPosition {
			neigboorPositions = append(neigboorPositions, theNeighboorPosition)
		}
	}

	return neigboorPositions
}

func neigboorRelativePosition(neigboorDirection NeigboorDirection) [2]int16 {
	switch neigboorDirection {
	case Above:
		return [2]int16{-1, 0}
	case Below:
		return [2]int16{1, 0}
	case Left:
		return [2]int16{0, -1}
	case Right:
		return [2]int16{0, 1}
	}
	panic("Unknown NeigboorDirection" + fmt.Sprintf("%c", neigboorDirection))
}

func tileAt(mainboard Board, row int, col int) Tile {
	return mainboard[row][col]
}

func mainboardToMicroseconds(mainboard Board) int {
	return utils.ReduceWithIndex(mainboard,
		func(line []Tile, accLines int, lineIndex int) int {
			return accLines + utils.ReduceWithIndex(line,
				func(tile Tile, accTiles int, tileIndex int) int {
					return accTiles + tileToMicroseconds(lineIndex, tileIndex, tile)
				}, 0)
		}, 0)
}

func tileToMicroseconds(row int, col int, tile Tile) int {
	return positionFactor(row, col) * tileToMicrosecond(tile)
}

func positionFactor(row int, col int) int {
	return 1 + row + 1000*col
}

func tileToMicrosecond(tile Tile) int {
	switch tile {
	case Vertical:
		return 2
	case Horizontal:
		return 3
	case DownAndRight:
		return 5
	case DownAndLeft:
		return 7
	case UpAndRight:
		return 11
	case UpAndLeft:
		return 13
	case Obstruction:
		return 0
	case Damaged:
		return 0
	}
	panic("Unrecognized tile : " + string(tile))
}
