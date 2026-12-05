package main

import (
	"adventofcode2026/src/testutils"
	"adventofcode2026/src/utils"
	"strings"
	"testing"
)

func TestDay3Part1(t *testing.T) {
	t.Run("common puzzle input", func(t *testing.T) {
		testutils.AssertEqual(t, Day3Part1([]string{"#...#", ".....", ".....", ".....", "#...#"}), 1)
		testutils.AssertEqual(t, Day3Part1([]string{".#..#", ".....", ".....", ".#..#", "....."}), 1)
		testutils.AssertEqual(t, Day3Part1([]string{".....", ".....", ".##..", ".##..", "....."}), 1)
		testutils.AssertEqual(t, Day3Part1([]string{"#.###", ".##.#", "##.##", ".#.#.", ".##.#"}), 1)
		testutils.AssertEqual(t, Day3Part1([]string{"#..#", ".##.", ".##.", "#..#"}), 2)
		testutils.AssertEqual(t, Day3Part1([]string{"#...#", ".....", "..#.#", ".....", "#.#.#"}), 2)
		testutils.AssertEqual(t, Day3Part1([]string{"#...#..", ".......", "..#...#", ".......", "#...#..", ".......", "..#...#"}), 2)
		testutils.AssertEqual(t, Day3Part1([]string{".##..", ".##.#", ".....", "#.##.", "..##."}), 2)
		testutils.AssertEqual(t, Day3Part1([]string{"#.#.#", ".....", "#.#.#", ".....", "#.#.#"}), 5)
		testutils.AssertEqual(t, Day3Part1([]string{"#####", "#####", "#####", "#####", "#####"}), 30)
	})
	t.Run("custom puzzle input", func(t *testing.T) {
		input, err := utils.ReadLines("../../../inputs/03.txt", func(s string) (string, error) { return strings.TrimSpace(s), nil })
		if err != nil {
			t.Fatal(err)
		}
		testutils.AssertEqual(t, Day3Part1(input), 320)
	})
}

func TestDay3Part2(t *testing.T) {
	t.Run("common puzzle input", func(t *testing.T) {
		testutils.AssertEqual(t, Day3Part2([]string{"#...#", ".....", ".....", ".....", "#...#"}), 1)
		testutils.AssertEqual(t, Day3Part2([]string{".#...", "....#", ".....", "#....", "...#."}), 1)
		testutils.AssertEqual(t, Day3Part2([]string{"..#..", ".....", "#...#", ".....", "..#.."}), 1)
		testutils.AssertEqual(t, Day3Part2([]string{"....#..", ".......", "#......", ".......", "......#", ".......", "..#...."}), 1)
		testutils.AssertEqual(t, Day3Part2([]string{"#..#..#", ".......", ".......", "#..#..#", ".......", ".......", "#..#..#"}), 6)
		testutils.AssertEqual(t, Day3Part2([]string{"..#....", "....#..", ".#....#", "...#...", "#....#.", "..#....", "....#.."}), 6)
		testutils.AssertEqual(t, Day3Part2([]string{"#.###", ".##.#", "##.##", ".#.#.", ".##.#"}), 5)
		testutils.AssertEqual(t, Day3Part2([]string{"#######", "#######", "#######", "#######", "#######", "#######", "#######"}), 196)
	})
	t.Run("custom puzzle input", func(t *testing.T) {
		input, err := utils.ReadLines("../../../inputs/03.txt", func(s string) (string, error) { return strings.TrimSpace(s), nil })
		if err != nil {
			t.Fatal(err)
		}
		testutils.AssertEqual(t, Day3Part2(input), 1263)
	})
}
