package main

import (
	"strings"

	"github.com/haasted/adventofcode26/internal/collect"
	"github.com/haasted/adventofcode26/internal/io"
	"github.com/samber/lo"
)

type distanceLookup map[rune]map[rune]int

// repeating pattern of six colors: red (r), orange (o), yellow (y), green (g), blue (b), and violet (v).
const colors = "roygbv"

func main() {
	program := collect.GetOnlyElement(io.LoadInput())
	// Note : There is indeed a color missing.

	println("Total distance:", calculateDistances(program))
	println("Longest possible distance: ", calculateLongestRoute(program))
}

// Part II
func calculateLongestRoute(program string) int {
	var (
		currentColor       = 'r' // Starting color
		programColorsCount = lo.CountValues([]rune(program))
		dist               = 6 // The distance from initial "r" to the first "r" in program. If 'r' is missing from program, calculate this instead.
		allDistances       = calculateMaxDistancesOrder()
	)

	for {
		// Calculate the distances between same color in one go
		count := programColorsCount[currentColor]
		dist += (count - 1) * len(colors)

		delete(programColorsCount, currentColor) // Remove letter from program
		if len(programColorsCount) == 0 {
			// All colors in program have been exhausted.
			break
		}

		// Find next color
		distanceToOtherColors := allDistances[currentColor]

		// jumpDist is the distance between one grouping of same color and the next grouping.
		for jumpDist := 5; jumpDist >= 0; jumpDist-- {
			color := distanceToOtherColors[jumpDist]
			if programColorsCount[color] == 0 {
				continue
			}
			dist += jumpDist
			currentColor = color
			break
		}
	}

	return dist
}

func calculateMaxDistancesOrder() map[rune][]rune {
	var (
		searcher   = []rune(strings.Repeat(colors, 2))
		colorCount = len(colors)
		colors     = map[rune][]rune{}
	)

	// start at the second instance and move towards the end
	for idx := colorCount; idx < len(searcher); idx++ {
		// grab the preceding 6 characters. They are the ordered by distance with 0 being the one furthest away.
		colors[searcher[idx]] = searcher[idx-colorCount : idx]
	}

	return colors
}

// Part I
func calculateDistances(program string) (distance int) {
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
