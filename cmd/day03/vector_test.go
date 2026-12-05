package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInvert(t *testing.T) {
	v1 := vector{1, 2}
	v2 := v1.rotate90DegreesClockwise()

	assert.Equal(t, vector{2, -1}, v2)
}

func TestApply(t *testing.T) {
	p := vector{1, 2}.applyToCell(coord{5, 5})
	assert.Equal(t, coord{6, 7}, p)
}
