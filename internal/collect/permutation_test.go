package collect

import (
	"fmt"
	"slices"
	"testing"
)

func TestPermutation(t *testing.T) {
	for v := range Permute([]int{1, 2, 3, 4, 5}, 1) {
		println(v)
	}

}

func TestIndexGenerator(t *testing.T) {
	// fn := createFn(5, nil)
	// fn = createFn(5, fn)

	fn := createIndexGenerator(5, 2)

	for range 30 {
		overflow, res := fn()
		fmt.Printf("%+v - Overflow? %v\n", res, overflow)
	}

}

type idxGen func() (bool, []int)

func createIndexGenerator(maxIndex, size int) (res idxGen) {
	for range size {
		res = createFn(maxIndex, res)
	}
	return
}

// TODO Make it iterate through a generic slice
func createFn(maxIndex int, next idxGen) idxGen {
	val := 0

	return func() (overflow bool, res []int) {
		if next == nil {
			res = []int{val}
			val++
			if val == maxIndex {
				val = 0
				overflow = true
			}
			return
		}

		overflow, res = next()
		res = slices.Insert(res, 0, val)

		if overflow {
			val++
		}

		if val == maxIndex {
			val = 0
			overflow = true
		}

		return
	}
}
