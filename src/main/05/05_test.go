package main

import (
	"adventofcode2026/src/testutils"
	"adventofcode2026/src/utils"
	"strings"
	"testing"
)

func TestDay5Part1(t *testing.T) {
	t.Run("common puzzle input", func(t *testing.T) {
		testutils.AssertEqual(t, Day5Part1("[9] [*9] [/2] [1->9] [oct] [bksp]"), 4268)
	})
	t.Run("custom puzzle input", func(t *testing.T) {
		input, err := utils.ReadLines("../../../inputs/05.txt", func(s string) (string, error) { return strings.TrimSpace(s), nil })
		if err != nil {
			t.Fatal(err)
		}
		testutils.AssertEqual(t, Day5Part1(input[0]), 14771)
	})
}

func TestDay5Part2(t *testing.T) {
	t.Run("common puzzle input", func(t *testing.T) {
		testutils.AssertEqual(t, Day5Part2("[9] [*9] [/2] [1->9] [oct] [bksp]"), 35332647)
	})
	t.Run("custom puzzle input", func(t *testing.T) {
		input, err := utils.ReadLines("../../../inputs/05.txt", func(s string) (string, error) { return strings.TrimSpace(s), nil })
		if err != nil {
			t.Fatal(err)
		}
		testutils.AssertEqual(t, Day5Part2(input[0]), 43203833)
	})
}
