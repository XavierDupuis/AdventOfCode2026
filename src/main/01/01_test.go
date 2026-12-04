package main

import (
	"adventofcode2026/src/testutils"
	"adventofcode2026/src/utils"
	"strconv"
	"testing"
)

func TestDay1Part1(t *testing.T) {
	t.Run("common puzzle input", func(t *testing.T) {
		input := [...]int{57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}
		testutils.AssertEqual(t, Day1Part1(input[:]), 186276)
	})
	t.Run("custom puzzle input", func(t *testing.T) {
		input, err := utils.ReadLines("../../../inputs/01.txt", strconv.Atoi)
		if err != nil {
			t.Fatal(err)
		}
		testutils.AssertEqual(t, Day1Part1(input), 122120325)
	})
}

func TestDay1Part2(t *testing.T) {
	t.Run("common puzzle input", func(t *testing.T) {
		input := [...]int{57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}
		testutils.AssertEqual(t, Day1Part2(input[:]), 193050)
	})
	t.Run("custom puzzle input", func(t *testing.T) {
		input, err := utils.ReadLines("../../../inputs/01.txt", strconv.Atoi)
		if err != nil {
			t.Fatal(err)
		}
		testutils.AssertEqual(t, Day1Part2(input), 134809948)
	})
}
