package main

import (
	"sort"
)

func Day1Part1(input []int) int {
	return product(topN(sortedOccurences(toOccurences(input)), 3))
}

func Day1Part2(input []int) int {
	return product(bottomN(sortedOccurences(toOccurences(input)), 3))
}

func toOccurences(numbers []int) map[int]int {
	occurences := map[int]int{}
	for _, number := range numbers {
		occurences[number] += 1
	}
	return occurences
}

func sortedOccurences(occurences map[int]int) []int {
	occurenceKeys := KeysFromMap(occurences)
	sort.Slice(occurenceKeys, func(i int, j int) bool {
		return occurences[occurenceKeys[i]] > occurences[occurenceKeys[j]]
	})
	return occurenceKeys
}

func KeysFromMap[T comparable, K any](theMap map[T]K) []T {
	keys := make([]T, 0, len(theMap))
	for key := range theMap {
		keys = append(keys, key)
	}
	return keys
}

func topN(numbers []int, n int) []int {
	return numbers[:n]
}

func bottomN(numbers []int, n int) []int {
	return numbers[len(numbers)-n:]
}

func product(numbers []int) int {
	if len(numbers) == 0 {
		return 0
	}
	product := 1
	for _, number := range numbers {
		product *= number
	}
	return product
}
