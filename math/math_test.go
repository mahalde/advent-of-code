package math_test

import (
	"testing"

	"github.com/mahalde/advent-of-code/math"
)

func TestAbs(t *testing.T) {
	test := []struct {
		number   int
		expected int
	}{
		{5, 5},
		{-5, 5},
		{0, 0},
		{10, 10},
		{-10, 10},
	}

	for _, tt := range test {
		if math.Abs(tt.number) != tt.expected {
			t.Errorf("Expected %v, but got %v", tt.expected, math.Abs(tt.number))
		}
	}
}

func TestMod(t *testing.T) {
	test := []struct {
		a, m     int
		expected int
	}{
		{7, 5, 2},
		{-7, 5, 3},
		{-5, 5, 0},
		{0, 5, 0},
		{-201, 100, 99},
	}

	for _, tt := range test {
		if got := math.Mod(tt.a, tt.m); got != tt.expected {
			t.Errorf("Mod(%v, %v): expected %v, but got %v", tt.a, tt.m, tt.expected, got)
		}
	}
}

func TestForwardSteps(t *testing.T) {
	test := []struct {
		from, to, size int
		expected       int
	}{
		{0, 3, 6, 3},
		{4, 1, 6, 3},
		{5, 0, 6, 1},
		{2, 2, 6, 6},
		{0, 0, 1, 1},
		{-1, 2, 6, 3},
		{0, 8, 6, 2},
	}

	for _, tt := range test {
		if got := math.ForwardSteps(tt.from, tt.to, tt.size); got != tt.expected {
			t.Errorf("ForwardSteps(%v, %v, %v): expected %v, but got %v", tt.from, tt.to, tt.size, tt.expected, got)
		}
	}
}
