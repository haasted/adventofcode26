package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/haasted/adventofcode26/internal/collect"
	"github.com/haasted/adventofcode26/internal/io"
	"github.com/stretchr/testify/assert"
)

func TestParsing(t *testing.T) {
	program := collect.GetOnlyElement(io.LoadInput())

	for i := range strings.SplitSeq(program, " ") {
		op := parseOperation(i) // Panic if instruction not recognized.
		fmt.Printf("%s -> %#v\n", i, op)
	}
}

func TestConstantOp(t *testing.T) {
	op := constantOp{5}

	val := 0
	val = op.do(val)
	assert.Equal(t, 5, val)

	val = op.do(val)
	assert.Equal(t, 55, val)

	val = op.do(9)
	assert.Equal(t, 95, val)
}

func TestReplace(t *testing.T) {
	op := replaceOp{"1", "2"}

	assert.Equal(t, 202, op.do(101))
	assert.Equal(t, 55, op.do(55))

}

func TestOct(t *testing.T) {
	val := 123

	val = octOp.do(val)
	assert.Equal(t, 173, val)

	val = octOp.do(val)
	assert.Equal(t, 255, val)
}

func TestBksp(t *testing.T) {
	val := 7291

	for _, expected := range []int{729, 72, 7, 0} {
		val = bkspOp.do(val)
		assert.Equal(t, expected, val)
	}
}
func TestExecute(t *testing.T) {
	tcs := []struct {
		program string
		result  int
	}{
		{"[5] [3] [9]", 539},
		{"", 0},
		{"[9] [oct] [bksp]", 1},
		{"[9] [/2] [/2]", 2},
		{"[9] [/2]", 4},
		{"[9] [oct] [/2]", 5},
		{"[9] [*9] [bksp]", 8},
		{"[9]", 9},
		{"[9] [oct]", 11},
		{"[9] [oct] [oct]", 13},
		{"[9] [/2] [*9]", 36},
		{"[9] [*9] [/2]", 40},
		{"[9] [9] [/2]", 49},
		{"[9] [*9]", 81},
		{"[9] [*9] [1->9]", 89},
		{"[9] [9]", 99},
		{"[9] [oct] [9]", 119},
		{"[9] [*9] [oct]", 121},
		{"[9] [9] [oct]", 143},
		{"[9] [*9] [*9]", 729},
		{"[9] [*9] [9]", 819},
		{"[9] [9] [*9]", 891},
		{"[9] [9] [9]", 999},
	}

	for _, tc := range tcs {
		t.Run(fmt.Sprintf("Program %s", tc.program), func(t *testing.T) {
			ops := parseProgram(tc.program)
			assert.Equal(t, tc.result, execute(ops...))
		})
	}

}
