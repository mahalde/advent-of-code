package main

import (
	"cmp"
	"fmt"

	"github.com/mahalde/advent-of-code/conv"
	"github.com/mahalde/advent-of-code/datastructures"
	"github.com/mahalde/advent-of-code/files"
)

func main() {
	if err := files.FetchPuzzleInputIfNotExists("2026", "01"); err != nil {
		panic(err)
	}
	input := files.ParsePuzzleInput("2026", "01", "\n")

	solution1 := SolvePart1(input)
	fmt.Printf("Part 1: %d\n", solution1)
	solution2 := SolvePart2(input)
	fmt.Printf("Part 2: %d\n", solution2)
}

func SolvePart1(input []string) int {
	sortedIDs := sortInput(input)

	return sortedIDs[0] * sortedIDs[1] * sortedIDs[2]
}

func SolvePart2(input []string) int {
	sortedIDs := sortInput(input)
	l := len(sortedIDs)
	return sortedIDs[l-1] * sortedIDs[l-2] * sortedIDs[l-3]
}

func sortInput(input []string) []int {
	nums := conv.ToIntSlice(input)
	ids := datastructures.NewCounter(nums...)
	return ids.MostCommon(cmp.Compare[int])
}
