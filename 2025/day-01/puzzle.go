package main

import (
	"fmt"

	"github.com/mahalde/advent-of-code/conv"
	"github.com/mahalde/advent-of-code/files"
	"github.com/mahalde/advent-of-code/math"
)

func main() {
	if err := files.FetchPuzzleInputIfNotExists("2025", "01"); err != nil {
		panic(err)
	}
	input := files.ParsePuzzleInput("2025", "01", "\n")

	solution1 := SolvePart1(input)
	fmt.Printf("Part 1: %d\n", solution1)
	solution2 := SolvePart2(input)
	fmt.Printf("Part 2: %d\n", solution2)
}

func SolvePart1(input []string) int {
	dial, timesZero := 50, 0
	for _, line := range input {
		dial = math.Mod(dial+parseRotation(line), 100)
		if dial == 0 {
			timesZero++
		}
	}
	return timesZero
}

func SolvePart2(input []string) int {
	dial, timesZero := 50, 0
	for _, line := range input {
		rotation := parseRotation(line)
		first := math.ForwardSteps(dial, 0, 100)
		if rotation < 0 {
			first = math.ForwardSteps(0, dial, 100)
		}
		if math.Abs(rotation) >= first {
			timesZero += 1 + (math.Abs(rotation)-first)/100
		}
		dial = math.Mod(dial+rotation, 100)
	}
	return timesZero
}

// parseRotation turns a line like "R48" or "L5" into a signed number of clicks:
// positive for right, negative for left.
func parseRotation(line string) int {
	amount := conv.ToInt(line[1:])
	if line[0] == 'L' {
		return -amount
	}
	return amount
}
