package main

import (
	"adventofcode2026/src/testutils"
	"adventofcode2026/src/utils"
	"strings"
	"testing"
)

func TestDay10Part1(t *testing.T) {
	t.Run("common puzzle input", func(t *testing.T) {
		testutils.AssertEqual(t, Day10Part1([]string{
			"###################",
			"#@#...#@....#@....#",
			"#.#.#.#.###.#.#####",
			"#...#.#.#.#.#.#...#",
			"#.#####.#.#.#.#.#.#",
			"#....S#...#S#...#S#",
			"###################",
			"",
			"#########################",
			"#@..#.#@....#@..#.#@....#",
			"#.###.#.#####.#.#.#####.#",
			"#.....#.#...#.#.#.#.#...#",
			"#####.#.#.###.###.#.#.###",
			"#....S#....S#....S#....S#",
			"#########################",
			"",
			"#########################",
			"#@..#...#@....#.#@......#",
			"#.#.#.#.#.#####.#.#.#####",
			"#.#...#.#.#.....#.#.....#",
			"#.#######.#.###.#.#####.#",
			"#...#...#.#...#.#.#...#.#",
			"#.#.#.###.###.#.#.###.#.#",
			"#.#....S#.....#S#...#..S#",
			"#########################",
		}), 48384)
	})
	t.Run("custom puzzle input", func(t *testing.T) {
		input, err := utils.ReadLines("../../../inputs/10.txt", func(s string) (string, error) { return strings.TrimSpace(s), nil })
		if err != nil {
			t.Fatal(err)
		}
		testutils.AssertEqual(t, Day10Part1(input), 43687987200)
	})
}
