package main

import (
	"adventofcode2026/src/testutils"
	"adventofcode2026/src/utils"
	"strings"
	"testing"
)

func TestDay9Part1(t *testing.T) {
	t.Run("common puzzle input", func(t *testing.T) {
		testutils.AssertEqual(t, Day9Part1([]string{
			"...#..",
			"......",
			"F...F.",
			"L..7..",
			"......",
			"...#..",
		}), 290521)
		testutils.AssertEqual(t, Day9Part1([]string{
			"F-7",
			"|#|",
			"L-J",
		}), 50104)
		testutils.AssertEqual(t, Day9Part1([]string{
			"..........",
			".|.F..|...",
			"..|....-..",
			"...L.F-..J",
			"L...#...-.",
			".....-...|",
			"..7#L..|..",
			"|.........",
			"..||..-.-.",
			"..........",
		}), 1853455)
	})
	t.Run("custom puzzle input", func(t *testing.T) {
		input, err := utils.ReadLines("../../../inputs/09.txt", func(s string) (string, error) { return strings.TrimSpace(s), nil })
		if err != nil {
			t.Fatal(err)
		}
		testutils.AssertEqual(t, Day9Part1(input), 8116659078)
	})
}
