package main

import (
	"adventofcode2026/src/testutils"
	"adventofcode2026/src/utils"
	"strings"
	"testing"
)

func TestDay7Part1(t *testing.T) {
	t.Run("common puzzle input", func(t *testing.T) {
		y, x := Day7Part1([]string{
			"A is at 10606,13707",
			"B is +17,-161 from A",
			"C is -91,+60 from D",
			"E is at 10379,13888",
			"G is +0,-0 from H",
			"SHOVEL is between F and C",
			"F is at 9960,13817",
			"D is between E and B",
		})
		testutils.AssertEqual(t, y, 10185)
		testutils.AssertEqual(t, x, 13797)
	})
	t.Run("custom puzzle input", func(t *testing.T) {
		input, err := utils.ReadLines("../../../inputs/07.txt", func(s string) (string, error) { return strings.TrimSpace(s), nil })
		if err != nil {
			t.Fatal(err)
		}
		y, x := Day7Part1(input)
		testutils.AssertEqual(t, y, 16928)
		testutils.AssertEqual(t, x, 11365)
	})
}
