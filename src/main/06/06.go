package main

import (
	"adventofcode2026/src/utils"
	"fmt"
	"maps"
	"strconv"
	"strings"
)

type Edge struct {
	first  int
	second int
}

func Day6Part1(input []string) int {
	edges := toEdges(input)
	nodesByNode := getNodesByNode(edges)
	grid := gridForNodes(nodesByNode)
	y, x := CenterCoordinatesOf(grid)
	return grid[y][x]
}

func CenterCoordinatesOf(grid [][]int) (int, int) {
	y := len(grid) / 2
	x := len(grid[0]) / 2
	return y, x
}

func gridForNodes(nodesByNode map[int]map[int]struct{}) [][]int {
	cornerNodes := GetNodesWithNEdges(nodesByNode, 2)
	edgeNodes := GetNodesWithNEdges(nodesByNode, 3)
	otherNodes := GetNodesWithNEdges(nodesByNode, 4)

	grid := [][]int{}
	firstRow := BuildFirstRow(cornerNodes, edgeNodes, nodesByNode)
	grid = append(grid, firstRow)

	maps.Copy(otherNodes, cornerNodes)
	maps.Copy(otherNodes, edgeNodes)

	previousRow := firstRow
	for len(otherNodes) > 0 {
		nextRow := BuildNextRow(previousRow, otherNodes, nodesByNode)
		grid = append(grid, nextRow)
		previousRow = nextRow
	}

	return grid
}

func BuildNextRow(previousRow []int, otherNodes map[int]struct{}, nodesByNode map[int]map[int]struct{}) []int {
	return utils.Map(previousRow, func(previousRowNode int) int { return GetNeighboor(previousRowNode, otherNodes, nodesByNode) })
}

func GetNeighboor(node int, otherNodes map[int]struct{}, nodesByNode map[int]map[int]struct{}) int {
	hasNeighboor, neighboorNode := PopNeighboor(node, otherNodes, nodesByNode)
	if !hasNeighboor {
		panic("No neighboor for " + fmt.Sprintf("%c", node))
	}
	return neighboorNode
}

func BuildFirstRow(cornerNodes map[int]struct{}, edgeNodes map[int]struct{}, nodesByNode map[int]map[int]struct{}) []int {
	firstRow := []int{}

	firstCorner := FirstKey(cornerNodes)
	firstRow = append(firstRow, firstCorner)
	maps.DeleteFunc(cornerNodes, func(key int, _ struct{}) bool { return key == firstCorner })

	hasNeighboor, neigboorNode := PopNeighboor(firstCorner, edgeNodes, nodesByNode)
	for hasNeighboor {
		firstRow = append(firstRow, neigboorNode)
		hasNeighboor, neigboorNode = PopNeighboor(neigboorNode, edgeNodes, nodesByNode)
	}

	lastNode := firstRow[len(firstRow)-1]
	hasCorner, secondCorner := PopNeighboor(lastNode, cornerNodes, nodesByNode)
	if !hasCorner {
		panic("No second corner found")
	}

	firstRow = append(firstRow, secondCorner)
	return firstRow
}

func PopNeighboor(theNode int, neighboors map[int]struct{}, nodesByNode map[int]map[int]struct{}) (bool, int) {
	neighboorsOfTheNode := nodesByNode[theNode]
	for neighboorOfTheNode := range neighboorsOfTheNode {
		_, neighboorIsAnEdge := neighboors[neighboorOfTheNode]
		if neighboorIsAnEdge {
			maps.DeleteFunc(neighboors, func(key int, _ struct{}) bool { return key == neighboorOfTheNode })
			return true, neighboorOfTheNode
		}
	}
	return false, -1
}

func FirstKey[T comparable, U any](theMap map[T]U) T {
	return FilterFirstKey(theMap, func(key T) bool { return true })
}

func FilterFirstKey[T comparable, U any](theMap map[T]U, keep func(T) bool) T {
	for key := range theMap {
		if keep(key) {
			return key
		}
	}
	panic("No matching key")
}

func GetNodesWithNEdges(nodesByNode map[int]map[int]struct{}, n int) map[int]struct{} {
	results := map[int]struct{}{}
	for node, nodes := range nodesByNode {
		if len(nodes) == n {
			results[node] = struct{}{}
		}
	}
	return results
}

func getNodesByNode(edges []Edge) map[int](map[int]struct{}) {
	nodesByNode := map[int](map[int]struct{}){}
	for _, edge := range edges {
		if nodesByNode[edge.first] == nil {
			nodesByNode[edge.first] = make(map[int]struct{})
		}
		if nodesByNode[edge.second] == nil {
			nodesByNode[edge.second] = make(map[int]struct{})
		}
		nodesByNode[edge.first][edge.second] = struct{}{}
		nodesByNode[edge.second][edge.first] = struct{}{}
	}
	return nodesByNode
}

func toEdges(lines []string) []Edge {
	return utils.FlatMap(lines, lineToEdges)
}

func lineToEdges(line string) []Edge {
	parts := strings.SplitN(line, "-", 2)
	if len(parts) != 2 {
		panic("invalid line : " + line)
	}

	first, err := strconv.Atoi(parts[0])
	if err != nil {
		panic("invalid integer on line : " + line)
	}

	secondArray := strings.Split(parts[1], ",")
	seconds := make([]int, 0, len(secondArray))
	for _, value := range secondArray {
		n, err := strconv.Atoi(value)
		if err != nil {
			panic("invalid integer on line : " + line)
		}
		seconds = append(seconds, n)
	}

	edges := []Edge{}
	for _, second := range seconds {
		edges = append(edges, Edge{first: first, second: second})
	}
	return edges
}

func Day6Part2(input []string, references [3][2]int, targetNode int) (int, int) {
	return 0, 0
}
