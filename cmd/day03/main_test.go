package main

import (
	"fmt"
	"testing"

	"github.com/haasted/adventofcode26/internal/strings"
	"github.com/stretchr/testify/assert"
)

var testcase1 []string = strings.StringToLines(`
#...#
.....
.....
.....
#...#
`)

// Contains a single square
var testcase2 []string = strings.StringToLines(`
#.###
.##.#
##.##
.#.#.
.##.#
`)

// Contains 2 squares
var testcase3 []string = strings.StringToLines(`
#..#
.##.
.##.
#..#
`)

// Contains 5 squares
var testcase4 []string = strings.StringToLines(`
#.#.#
.....
#.#.#
.....
#.#.#
`)

// Contains 30 squares
var testcase5 []string = strings.StringToLines(`
#####
#####
#####
#####
#####
`)

func TestCountAllSquares(t *testing.T) {
	tests := []struct {
		sqCount int
		grid    []string
	}{
		{1, testcase1},
		{1, testcase2},
		{2, testcase3},
		{5, testcase4},
		{30, testcase5},
	}

	for idx, tc := range tests {
		t.Run(fmt.Sprintf("Test %d", idx), func(t *testing.T) {
			g := parseMap(tc.grid)
			assert.Equal(t, tc.sqCount, g.countAllSquares())
		})
	}
}

func TestCountSquares1(t *testing.T) {
	g := parseMap(testcase1)

	assert.Equal(t, 1, g.countSquaresFrom(0, 0))
	assert.Equal(t, 0, g.countSquaresFrom(1, 1))
}

func TestCountSquares2(t *testing.T) {
	g := parseMap(testcase2)

	assert.Equal(t, 0, g.countSquaresFrom(0, 0))
}

func TestCountSquares3(t *testing.T) {
	g := parseMap(testcase3)

	assert.Equal(t, 1, g.countSquaresFrom(0, 0))
	assert.Equal(t, 1, g.countSquaresFrom(1, 1))
}
func TestCountSquare4(t *testing.T) {
	g := parseMap(testcase4)

	assert.Equal(t, 2, g.countSquaresFrom(0, 0))
	assert.Equal(t, 1, g.countSquaresFrom(2, 2))
}

func TestIteration(t *testing.T) {
	tests := []struct {
		expectedCount int
		grid          []string
	}{
		{4, testcase1},
		{16, testcase2},
		{8, testcase3},
		{9, testcase4},
		{25, testcase5},
	}
	for idx, tc := range tests {
		t.Run(fmt.Sprintf("Test %d", idx), func(t *testing.T) {
			g := parseMap(tc.grid)

			treeCount := 0
			g.iterateTrees(func(x, y int) {
				treeCount++
			})

			assert.Equal(t, tc.expectedCount, treeCount)
		})
	}
}

func TestParsing1(t *testing.T) {
	assert := assert.New(t)

	g := parseMap(testcase1)

	assert.Len(g.cells, 5)

	assert.True(g.isTree(0, 0))
	assert.True(g.isTree(4, 0))

	assert.False(g.isTree(1, 0))
}
func TestParsing2(t *testing.T) {
	assert := assert.New(t)

	g := parseMap(testcase2)

	assert.Len(g.cells, 5)

	assert.True(g.isTree(0, 0))
	assert.True(g.isTree(2, 0))
	assert.True(g.isTree(3, 0))
	assert.True(g.isTree(4, 0))

	assert.False(g.isTree(1, 0))
	assert.False(g.isTree(0, 1))
}
