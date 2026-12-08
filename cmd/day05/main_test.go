package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDay2(t *testing.T) {
	// So, if the displayed value were 4096, pushing [*2] would change the value to 8192.
	// However, pushing [*2] while the screen shows 8192 would have no effect,
	// leaving the displayed value as 8192.

	val := 4096

	program := []operation{multOp{2}, multOp{2}}
	for _, instruction := range program {
		tmpval := instruction.do(val)
		if tmpval > 9999 {
			continue
		}

		val = tmpval
	}

	assert.Equal(t, 8192, val)
}
