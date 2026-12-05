package main

import (
	"adventofcode2026/src/testutils"
	"adventofcode2026/src/utils"
	"strings"
	"testing"
)

func TestDay2Part1(t *testing.T) {
	t.Run("common puzzle input", func(t *testing.T) {
		testutils.AssertEqual(t, Day2Part1("roygbv"), 11)
		testutils.AssertEqual(t, Day2Part1("vbgyor"), 30)
		testutils.AssertEqual(t, Day2Part1("vvvvvv"), 35)
	})
	t.Run("custom puzzle input", func(t *testing.T) {
		input, err := utils.ReadLines("../../../inputs/02.txt", func(s string) (string, error) { return strings.TrimSpace(s), nil })
		if err != nil {
			t.Fatal(err)
		}
		testutils.AssertEqual(t, Day2Part1(input[0]), 3492)
	})
}

func TestDay2Part2(t *testing.T) {
	t.Run("common puzzle input", func(t *testing.T) {
		testutils.AssertEqual(t, Day2Part2("rybryb"), 32)
		testutils.AssertEqual(t, Day2Part2("vrvbvg"), 33)
		testutils.AssertEqual(t, Day2Part2("groovyyoyo"), 55)
		testutils.AssertEqual(t, Day2Part2("roygbvroygbvroygbv"), 103)
	})
	t.Run("custom puzzle input", func(t *testing.T) {
		input, err := utils.ReadLines("../../../inputs/02.txt", func(s string) (string, error) { return strings.TrimSpace(s), nil })
		if err != nil {
			t.Fatal(err)
		}
		testutils.AssertEqual(t, Day2Part2(input[0]), 5749)
	})
}
