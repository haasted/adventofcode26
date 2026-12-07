package collect

import (
	"iter"
	"slices"

	"github.com/samber/lo/mutable"
)

// Creates all permutations of the input in the given length
// Allows duplicates
func Permute[T any](items []T, size int) iter.Seq[T] {
	cp := make([]T, len(items))
	copy(cp, items)
	mutable.Shuffle(cp)

	return func(yield func(T) bool) {
		for _, val := range cp {
			if !yield(val) {
				return
			}
		}
	}
}

// TODO Make compatible with iter.seq

type idxGen[T any] func() (bool, []T)

func createIndexGenerator[T any](values []T, size int) (res idxGen[T]) {
	for range size {
		res = createFn(values, res)
	}
	return
}

func createFn[T any](values []T, next idxGen[T]) idxGen[T] {
	index := 0

	return func() (overflow bool, res []T) {
		if next == nil {
			res = []T{values[index]}
			index++
			if index == len(values) {
				index = 0
				overflow = true
			}
			return
		}

		overflow, res = next()
		res = slices.Insert(res, 0, values[index])

		if overflow {
			index++
			overflow = false
		}

		if index == len(values) {
			index = 0
			overflow = true
		}

		return
	}
}
