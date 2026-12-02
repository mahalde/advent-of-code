package main

import (
	"testing"

	"github.com/mahalde/advent-of-code/assert"
)

func TestSolvePart1(t *testing.T) {
	input := []string{"roygbv"}
	solution := SolvePart1(input)
	assert.Equals(t, solution, 11)

	input[0] = "vbgyor"
	solution = SolvePart1(input)
	assert.Equals(t, solution, 30)

	input[0] = "vvvvvv"
	solution = SolvePart1(input)
	assert.Equals(t, solution, 35)
}

func TestSolvePart2(t *testing.T) {
	input := []string{"rybryb"}
	solution := SolvePart2(input)
	assert.Equals(t, solution, 32)

	input[0] = "vrvbvg"
	solution = SolvePart2(input)
	assert.Equals(t, solution, 33)

	input[0] = "groovyyoyo"
	solution = SolvePart2(input)
	assert.Equals(t, solution, 55)

	input[0] = "roygbvroygbvroygbv"
	solution = SolvePart2(input)
	assert.Equals(t, solution, 103)
}
