package main

import (
	"fmt"
	"testing"

	"github.com/haasted/adventofcode26/internal/strings"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

// Contains no grid aligned squares.
// Contains one rotated square
var testcase6 []string = strings.StringToLines(`
....#..
.......
#......
.......
......#
.......
..#....
`)

// Contains one rotated square
var testcase7 []string = strings.StringToLines(`
..#..
.....
#...#
.....
..#..
`)

// Contains one rotated square
var testcase8 []string = strings.StringToLines(`
.#...
....#
.....
#....
...#.
`)

// Contains 6 squares in total
var testcase9 []string = strings.StringToLines(`
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#
`)

// Contains 6 squares in total
var testcase10 []string = strings.StringToLines(`
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..
`)

// Contains 5 squares in total
var testcase11 []string = strings.StringToLines(`
#.###
.##.#
##.##
.#.#.
.##.#
`)

// Contains 196 squares in total
var testcase12 []string = strings.StringToLines(`
#######
#######
#######
#######
#######
#######
#######
`)

func TestCountAllSquares(t *testing.T) {
	tests := []struct {
		sqCount int
		grid    []string
	}{
		{6, testcase9},
		{6, testcase10},
		{5, testcase11},
		{196, testcase12},
	}

	for idx, tc := range tests {
		t.Run(fmt.Sprintf("Test %d", idx), func(t *testing.T) {
			g := parseMap(tc.grid)
			rotatedCount := g.countRotatedSquares()
			alignedCount := g.countGridAlignedSquares()
			assert.Equal(t, tc.sqCount, rotatedCount+alignedCount)
		})
	}
}

func TestCountAllRotatedSquares(t *testing.T) {
	tests := []struct {
		sqCount int
		grid    []string
	}{
		{1, testcase6},
		{1, testcase7},
		{1, testcase8},
	}

	for idx, tc := range tests {
		t.Run(fmt.Sprintf("Test %d", idx), func(t *testing.T) {
			g := parseMap(tc.grid)
			assert.Equal(t, tc.sqCount, g.countRotatedSquares())
		})
	}
}

func TestVerifyRotatedSquare(t *testing.T) {
	g := parseMap(testcase6)
	// Point to the top-most and left-most trees
	assert.True(t, g.verifyRotatedSquare(coord{4, 0}, coord{0, 2}))

	// Modify test data to destroy rotated square
	require.True(t, g.cells[4][6], "Data unexpected. Modify test.")
	g.cells[4][6] = false

	assert.False(t, g.verifyRotatedSquare(coord{4, 0}, coord{0, 2}))
}

func TestCountGridAlignedSquares(t *testing.T) {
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
			assert.Equal(t, tc.sqCount, g.countGridAlignedSquares())
		})
	}
}

func TestCountGridAlignedSquares1(t *testing.T) {
	g := parseMap(testcase1)

	assert.Equal(t, 1, g.countGridAlignedSquaresFrom(coord{0, 0}))
	assert.Equal(t, 0, g.countGridAlignedSquaresFrom(coord{1, 1}))
}

func TestCountGridAlignedSquares2(t *testing.T) {
	g := parseMap(testcase2)

	assert.Equal(t, 0, g.countGridAlignedSquaresFrom(coord{0, 0}))
}

func TestCountGridAlignedSquares3(t *testing.T) {
	g := parseMap(testcase3)

	assert.Equal(t, 1, g.countGridAlignedSquaresFrom(coord{0, 0}))
	assert.Equal(t, 1, g.countGridAlignedSquaresFrom(coord{1, 1}))
}
func TestCountGridAlignedSquare4(t *testing.T) {
	g := parseMap(testcase4)

	assert.Equal(t, 2, g.countGridAlignedSquaresFrom(coord{0, 0}))
	assert.Equal(t, 1, g.countGridAlignedSquaresFrom(coord{2, 2}))
}

func TestGridIteration(t *testing.T) {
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
			g.iterateTrees(func(_ coord) {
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

	assert.True(g.isTree(coord{0, 0}))
	assert.True(g.isTree(coord{4, 0}))

	assert.False(g.isTree(coord{1, 0}))
}
func TestParsing2(t *testing.T) {
	assert := assert.New(t)

	g := parseMap(testcase2)

	assert.Len(g.cells, 5)

	assert.True(g.isTree(coord{0, 0}))
	assert.True(g.isTree(coord{2, 0}))
	assert.True(g.isTree(coord{3, 0}))
	assert.True(g.isTree(coord{4, 0}))

	assert.False(g.isTree(coord{1, 0}))
	assert.False(g.isTree(coord{0, 1}))
}
