package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDistanceCalc(t *testing.T) {
	assert.Equal(t, 16, calculateDistances("obbvb"))
}

func TestDistancesBetweenColors(t *testing.T) {
	allDistances := calculateMaxDistancesOrder()
	// const colors = "roygbv". "roygbvroygbv""

	assert.Equal(t, allDistances['b'], []rune("bvroyg"))
	assert.Equal(t, allDistances['v'], []rune("vroygb"))

}
