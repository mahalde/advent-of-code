package datastructures

import (
	"cmp"
	"testing"

	"github.com/mahalde/advent-of-code/assert"
	"github.com/mahalde/advent-of-code/tuples"
)

func TestNewCounter(t *testing.T) {
	counter := NewCounter("a", "b", "a")
	assert.Equals(t, len(counter), 2)
	assert.Equals(t, counter["a"], 2)
	assert.Equals(t, counter["b"], 1)
	assert.Equals(t, counter["c"], 0)

	assert.Equals(t, len(NewCounter[int]()), 0)
}

func TestCounter_MostCommon(t *testing.T) {
	counter := NewCounter(3, 1, 2, 3, 2, 3, 4)

	assert.SlicesEqual(t, counter.MostCommon(cmp.Compare[int]), []int{3, 2, 1, 4})

	descending := func(a, b int) int { return cmp.Compare(b, a) }
	assert.SlicesEqual(t, counter.MostCommon(descending), []int{3, 2, 4, 1})

	assert.SlicesEqual(t, NewCounter[int]().MostCommon(cmp.Compare[int]), []int{})
}

func TestCounter_MostCommon_Struct(t *testing.T) {
	a, b := *tuples.NewTuple(1, 2), *tuples.NewTuple(0, 5)
	counter := NewCounter(a, b, a)

	byX := func(a, b tuples.Tuple) int { return cmp.Compare(a.X, b.X) }
	assert.SlicesEqual(t, counter.MostCommon(byX), []tuples.Tuple{a, b})
}
