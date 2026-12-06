package main

import (
	"fmt"
	"slices"
)

const colors = "roygbv"

type permutationDigit struct {
	next     *permutationDigit
	index    int
	alphabet string
}

func generateFromBarcode(bc barcode) (result *permutationDigit) {
	for _, c := range slices.Backward(bc) {
		tmp := &permutationDigit{
			next: result,
		}

		if c == '?' {
			tmp.alphabet = colors
		} else {
			tmp.alphabet = string(c)
		}

		result = tmp
	}

	return
}

func (pd *permutationDigit) getNext(max int) (result string, overflow bool) {
	if max == 0 {
		return
	}

	if pd.next == nil || max == 1 { // Is this the terminal node?
		result = string(pd.alphabet[pd.index])
		overflow = pd.inc()
		return
	}

	t, o := pd.next.getNext(max - 1)
	result = fmt.Sprintf("%c%s", pd.alphabet[pd.index], t)

	if o {
		overflow = pd.inc()
	}

	return
}

func (pd *permutationDigit) reset() {
	pd.index = 0

	if pd.next != nil {
		pd.next.reset()
	}
}

func (pd *permutationDigit) count(max int) (count int) {
	count = len(pd.alphabet)

	if max == 1 || pd.next == nil {
		return
	}

	count *= pd.next.count(max - 1)
	return
}

func (pd *permutationDigit) inc() bool {
	pd.index++
	if pd.index != len(pd.alphabet) {
		return false
	}

	pd.index = 0
	return true
}
