package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/haasted/adventofcode26/internal/io"
	"github.com/samber/lo"
)

type (
	barcode      []rune
	instructions []rune
)

func main() {
	in := io.LoadInput()
	count := 0
	for _, bc := range in {
		count += countInstructions(barcode(bc))
	}

	println("Total instruction count", count)

	// Part 2
	// Brute force will run forever, so new approach needed
	// Slice into chunks and see if the ? overlap with only a single color in specific columns
	giantInstruction := strings.Join(in, "")

	promisingChunksize := 0
	for chunkSize := range len(giantInstruction) {
		if checkChunk(chunkSize, giantInstruction) {
			promisingChunksize = chunkSize
			break
		}
	}

	if promisingChunksize == 0 {
		panic("Unable to find a promising chunk size.")
	}

	println("Trying out a chunk size of", promisingChunksize)
	pd := proposePattern(promisingChunksize, giantInstruction)

	insts, _ := pd.getNext(math.MaxInt)
	match := barcode(giantInstruction).matches(instructions(insts))
	println("Found a match?", match)
}

func proposePattern(chunksize int, input string) *permutationDigit {
	chunks := lo.ChunkString(input, chunksize)

	proposal := make([]rune, chunksize)
	for idx := range chunksize {
		for _, chunk := range chunks {
			if idx >= len(chunk) {
				continue
			}

			if chunk[idx] == '?' {
				continue
			}

			if proposal[idx] == 0 {
				proposal[idx] = rune(chunk[idx])
				continue
			}

			if proposal[idx] != rune(chunk[idx]) {
				panic("Collision")
			}
		}
	}

	for idx := range proposal {
		if proposal[idx] == 0 {
			proposal[idx] = '?' // Could actually just be a random color...
		}
	}

	return generateFromBarcode(barcode(proposal))
}

func checkChunk(chunkSizes int, input string) bool {
	if chunkSizes == 0 {
		return false
	}

	chunks := lo.ChunkString(input, chunkSizes)
	for x := range chunkSizes {
		column := []byte{}
		for _, c := range chunks {
			if x >= len(c) {
				continue
			}

			column = append(column, c[x])
		}
		uniq := lo.CountValues(column)
		if len(uniq) > 2 {
			return false
		}
	}
	fmt.Printf("Chunk size %d looks promising\n", chunkSizes)
	return true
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
