package datastructures

import (
	"cmp"
	"maps"
	"slices"
)

// Counter is a multiset that tracks how often each value occurs.
type Counter[T comparable] map[T]int

// NewCounter creates a counter containing the occurrences of the given values.
func NewCounter[T comparable](values ...T) Counter[T] {
	counter := make(Counter[T])
	for _, value := range values {
		counter[value]++
	}
	return counter
}

// MostCommon returns the distinct values sorted by their count in descending order.
// Values with the same count are ordered by tieBreak.
func (c Counter[T]) MostCommon(tieBreak func(a, b T) int) []T {
	return slices.SortedFunc(maps.Keys(c), func(a, b T) int {
		if order := cmp.Compare(c[b], c[a]); order != 0 {
			return order
		}
		return tieBreak(a, b)
	})
}
