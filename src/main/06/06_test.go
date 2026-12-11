package main

import (
	"adventofcode2026/src/testutils"
	"adventofcode2026/src/utils"
	"strings"
	"testing"
)

func TestDay6Part1(t *testing.T) {
	t.Run("common puzzle input", func(t *testing.T) {
		testutils.AssertEqual(t, Day6Part1([]string{"7-8", "6-9,8", "1-4,6", "5-7,6,2", "9-2,4", "3-1", "8-3"}), 6)
	})
	t.Run("custom puzzle input", func(t *testing.T) {
		input, err := utils.ReadLines("../../../inputs/06.txt", func(s string) (string, error) { return strings.TrimSpace(s), nil })
		if err != nil {
			t.Fatal(err)
		}
		testutils.AssertEqual(t, Day6Part1(input), 1591)
	})
}
}
