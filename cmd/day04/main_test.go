package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAlgorithm(t *testing.T) {
	tcs := []struct {
		pattern      string
		instructions int
	}{
		{"rgbrgbrgbr", 3},
		{"?rv", 2},
		{"o??v???y", 5},
		{"??bg?v??", 4},
		{"??b?????", 1},
		{"???", 1},
		{"vr?y", 4},
	}

	solveCount := 0
	for _, tc := range tcs {
		bc := barcode(tc.pattern)
		it := generateFromBarcode(bc)

	nextLength:
		for l := 1; l <= len(bc); l++ {
			for {
				insts, done := it.getNext(l)
				if bc.matches(instructions(insts)) {
					assert.Equal(t, tc.instructions, l)
					solveCount++
					break nextLength
				}

				if done {
					it.reset()
					break
				}
			}
		}
	}
	if solveCount != len(tcs) {
		assert.Fail(t, "Unsolved test cases detected", "cases: %d solved: %d", len(tcs), solveCount)
	}
}
