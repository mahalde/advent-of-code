package main

import (
	"fmt"
	"strings"

	"github.com/mahalde/advent-of-code/files"
	"github.com/mahalde/advent-of-code/math"
)

func main() {
	if err := files.FetchPuzzleInputIfNotExists("2026", "02"); err != nil {
		panic(err)
	}
	input := files.ParsePuzzleInput("2026", "02", "\n")

	solution1 := SolvePart1(input)
	fmt.Printf("Part 1: %d\n", solution1)
	solution2 := SolvePart2(input)
	fmt.Printf("Part 2: %d\n", solution2)
}

const pattern = "roygbv"

func SolvePart1(input []string) int {
	program := input[0]
	steps, pos := 0, 0

	for _, char := range program {
		idx := strings.IndexRune(pattern, char)
		steps += math.ForwardSteps(pos, idx, len(pattern))
		pos = idx
	}

	return steps
}

func SolvePart2(input []string) int {
	program := input[0]
	steps, pos := 0, 0

	for i := range len(pattern) {
		idx := (len(pattern) - i) % len(pattern)

		amount := strings.Count(program, string(pattern[idx]))
		if amount == 0 {
			continue
		}

		steps += math.ForwardSteps(pos, idx, len(pattern)) + len(pattern)*(amount-1)
		pos = idx
	}

	return steps
}
