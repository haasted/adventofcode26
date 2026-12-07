package main

import (
	"github.com/haasted/adventofcode26/internal/collect"
	"github.com/haasted/adventofcode26/internal/io"
)

func main() {
	inputs := io.LoadInput()
	inputLine := collect.GetOnlyElement(inputs)

	instructions := parseProgram(inputLine)
	numbers := make(map[int]bool)

	// Count all the ways to obtain numbers with 1, 2 and 3 keypresses
	for presses := 1; presses <= 3; presses++ {
		for program := range collect.Permute(instructions, presses) {
			val := execute(program...)
			numbers[val] = true
		}
	}

	sum := 0
	for k := range numbers {
		sum += k
	}

	println("Sum of all numbers", sum)
}
