package main

import (
	"strings"

	"github.com/haasted/adventofcode26/internal/collect"
	"github.com/haasted/adventofcode26/internal/io"
)

type distanceLookup map[rune]map[rune]int

// repeating pattern of six colors: red (r), orange (o), yellow (y), green (g), blue (b), and violet (v).

const colors = "roygbv"

func main() {
	program := collect.GetOnlyElement(io.LoadInput())

	println("Total distance:", calculateDistance(program))
}

func calculateDistance(program string) (distance int) {
	distances := preCalcDistances()
	currentColor := 'r'

	for _, color := range []rune(program) {
		distance += distances[currentColor][color]
		currentColor = color
	}

	return
}

func preCalcDistances() distanceLookup {
	lookup := make(map[rune]map[rune]int, len(colors))

	searcher := []rune(strings.Repeat(colors, 2))

	for idx, r := range []rune(colors) {
		lookup[r] = make(map[rune]int)

		for i := 1; i <= len(colors); i++ {
			lookup[r][searcher[idx+i]] = i
		}
	}

	return lookup
}
