package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDistanceCalc(t *testing.T) {
	assert.Equal(t, 16, calculateDistance("obbvb"))
}
