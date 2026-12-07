package main

import (
	"strings"

	"github.com/haasted/adventofcode26/internal/collect"
	"github.com/haasted/adventofcode26/internal/io"
)

func main() {
	inputs := io.LoadInput()
	inputLine := collect.GetOnlyElement(inputs)

	instructions := strings.Split(inputLine, " ")
	for _, i := range instructions {
		println(i)
	}

}
