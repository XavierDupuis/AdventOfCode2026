package main

import (
	"adventofcode2026/src/utils"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func Day8Part1(input []string) string {
	// return Day8Part2(input, 0)
	seed, start, length := toData(input)
	extendedSeed := seed
	currentIndex := 0
	currentWidth := 1
	for len(extendedSeed) < (start + length) {
		extension := extendedSeed[currentIndex : currentIndex+currentWidth]
		extendedSeed += utils.Reverse(extension)
		currentIndex++
		currentWidth++
	}
	return extendedSeed[start-1 : start+length-1]
}

func toData(input []string) (string, int, int) {
	seed := strings.TrimSpace(strings.Split(input[0], ":")[1])
	startString := strings.TrimSpace(strings.Split(input[1], ":")[1])
	start, errStart := strconv.Atoi(startString)
	if errStart != nil {
		panic("Could not read start")
	}
	lengthString := strings.TrimSpace(strings.Split(input[2], ":")[1])
	length, errLength := strconv.Atoi(lengthString)
	if errLength != nil {
		panic("Could not read length")
	}
	return seed, start, length
}

func Day8Part2(input []string, offset int) string {
	seed, start, length := toData(input)

	var result strings.Builder
	for index := start; index < start+length; index++ {
		result.WriteString(getLetterFromSeedAt(seed, index-1+offset))
	}

	return result.String()
}

//                         0 -> 5
//                      1, 2 -> 7, 6
//                   2, 3, 4 -> 10, 9, 8
//                3, 4, 5, 6 -> 14, 13, 12, 11
//             4, 5, 6, 7, 8 -> 19, 18, 17, 16, 15
//         5, 6, 7, 8, 9, 10 -> 25, 24, 23, 22, 21, 20

// i=0     	              0 -> N
// i=1                  1, 2 -> N+2, N+1
// i=2               2, 3, 4 -> N+5, N+4, N+3
// i=3            3, 4, 5, 6 -> N+9, N+8, N+7, N+6
// i=4         4, 5, 6, 7, 8 -> N+14, N+13, N+12, N+11, N+10
// i=5     5, 6, 7, 8, 9, 10 -> N+20, N+19, N+18, N+17, N+16, N+15
//                           ...
// i=k  k, ..., k+e, ..., 2k ->  N+ k(k+1)/2 + k, ..., N+ k(k+1)/2 + (k-e), ..., N+ k(k+1)/2 + 0

// x_0 = N + k_0(k_0+1)/2+ (k_0-e_0)
// k_0^2 + k_0 - 2(x_0-N) = 0
// k_0 = floor(solve(k_0^2 + k_0 - 2(x_0-N) = 0))
// x_k0 = N+k_0(k_0+1)/2
// e_0 = x_0 - x_k0

// x_1 = 2k_0 - e_0
// ...
// repeat with x_i until x_i < N
func getLetterFromSeedAt(seed string, position int) string {
	n := float64(len(seed))
	x_i := float64(position)
	k_i := 0.0

	for x_i >= n {
		k_i = math.Floor(positiveRootQuadratic(1, 1, -2*(x_i-n)))
		x_ki := n + k_i*(k_i+1)/2
		e_i := x_i - x_ki
		x_i = 2*k_i - e_i
	}

	result := string(seed[int(x_i)])
	return result
}

func solveQuadratic(a, b, c float64) (float64, float64, error) {
	discriminant := b*b - 4*a*c

	if discriminant < 0 {
		return 0, 0, fmt.Errorf("No real roots exist")
	}

	sqrtDiscriminant := math.Sqrt(discriminant)
	root1 := (-b + sqrtDiscriminant) / (2 * a)
	root2 := (-b - sqrtDiscriminant) / (2 * a)

	return root1, root2, nil
}

func positiveRootQuadratic(a, b, c float64) float64 {
	root1, root2, err := solveQuadratic(a, b, c)
	if err != nil {
		panic(err)
	}
	if root1 >= 0 {
		return root1
	}
	if root2 >= 0 {
		return root2
	}
	panic("No strictly positive root")
}
