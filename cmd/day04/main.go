package main

import (
	"fmt"

	"github.com/haasted/adventofcode26/internal/io"
)

type (
	barcode      []rune
	instructions []rune
)

func main() {
	in := io.LoadInput()

	count := 0
	for idx, bc := range in {
		println(idx)
		count += countInstructions(barcode(bc))
	}

	println("Total instruction count", count)
}

func countInstructions(bc barcode) int {
	it := generateFromBarcode(bc)

	for length := 1; length <= len(bc); length++ {
		for {
			insts, done := it.getNext(length)
			if bc.matches(instructions(insts)) {
				return length
			}

			if done {
				it.reset()
				break
			}
		}
	}

	panic(fmt.Sprintf("Unable to solve pattern %c", bc))
}

// Infinite iterator that cycles through the instructions
func (i instructions) cycle() func() rune {
	idx := 0
	return func() rune {
		r := i[idx]

		idx++
		if idx == len(i) {
			idx = 0
		}

		return r
	}
}

// Match a barcode against instructions
func (b barcode) matches(i instructions) bool {
	it := i.cycle()

	for _, c := range b {
		instruction := it()

		switch c {
		case '?':
		case instruction:

		default:
			return false
		}
	}

	return true
}
