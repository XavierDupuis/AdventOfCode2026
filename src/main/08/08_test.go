package main

import (
	"adventofcode2026/src/testutils"
	"adventofcode2026/src/utils"
	"strings"
	"testing"
)

func TestDay8Part1(t *testing.T) {
	t.Run("common puzzle input", func(t *testing.T) {
		testutils.AssertEqualString(t, Day8Part1([]string{
			"Seed: abcde",
			"Password start: 60",
			"Password length: 8",
		}), "dceacbed")
	})
	t.Run("custom puzzle input", func(t *testing.T) {
		input, err := utils.ReadLines("../../../inputs/08.txt", func(s string) (string, error) { return strings.TrimSpace(s), nil })
		if err != nil {
			t.Fatal(err)
		}
		testutils.AssertEqualString(t, Day8Part1(input), "mhsvkpmhfdvksdpm")
	})
}

func TestDay8Part2(t *testing.T) {
	t.Run("common puzzle input", func(t *testing.T) {
		testutils.AssertEqualString(t, Day8Part2([]string{
			"Seed: abcde",
			"Password start: 60",
			"Password length: 8",
		}, 100000000000000), "edebcaac")
	})
	t.Run("custom puzzle input", func(t *testing.T) {
		input, err := utils.ReadLines("../../../inputs/08.txt", func(s string) (string, error) { return strings.TrimSpace(s), nil })
		if err != nil {
			t.Fatal(err)
		}
		testutils.AssertEqualString(t, Day8Part2(input, 100000000000000), "vkpmshfdvkppdshf")
	})
}
