package main

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Use a more intuitive alphabet for test cases.
const testAlphabet = "0123456789"

func TestPermutationDigit1(t *testing.T) {
	var pd *permutationDigit
	for range 4 {
		current := &permutationDigit{
			next:     pd,
			alphabet: testAlphabet,
		}
		pd = current
	}

	assert.Equal(t, 10000, pd.count(math.MaxInt))
	assert.Equal(t, 100, pd.count(2))

	for i := range 150 {
		res, _ := pd.getNext(2)

		switch i { // sample
		case 5:
			assert.Equal(t, "05", res)
		case 100:
			assert.Equal(t, "00", res)
		case 105:
			assert.Equal(t, "05", res)
		case 122:
			assert.Equal(t, "22", res)
		}
	}
}
func TestPermutationDigit2(t *testing.T) {
	var pd *permutationDigit
	for range 4 {
		current := &permutationDigit{
			next:     pd,
			alphabet: testAlphabet,
		}
		pd = current
	}

	for range 15 {
		pd.getNext(math.MaxInt)
	}

	s, _ := pd.getNext(math.MaxInt)
	assert.Equal(t, "0015", s)

	pd.reset()

	s, _ = pd.getNext(math.MaxInt)
	assert.Equal(t, "0000", s)

	s, _ = pd.getNext(math.MaxInt)
	assert.Equal(t, "0001", s)
}

func TestGenerateFromBarcode(t *testing.T) {
	assert := assert.New(t)

	pd := generateFromBarcode(barcode("rgbrgbrgbr")) // Constant barcode
	assert.Equal(1, pd.count(math.MaxInt))

	pd = generateFromBarcode(barcode("?rv"))
	assert.Equal(6, pd.count(math.MaxInt))

	pd = generateFromBarcode(barcode("o??v???y"))
	assert.Equal(int(math.Pow(6, 5)), pd.count(math.MaxInt))
	assert.Equal(6, pd.count(2))
	assert.Equal(36, pd.count(3))
	assert.Equal(36, pd.count(4))
}
