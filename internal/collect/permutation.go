package collect

import (
	"iter"
	"slices"
)

// Creates all permutations of the input in the given length
// Allows duplicates
func Permute[T any](items []T, length int) iter.Seq[[]T] {
	fn := createIndexGenerator(items, length)

	return func(yield func([]T) bool) {
		for {
			overflow, val := fn()
			if !yield(val) || overflow {
				return
			}
		}
	}
}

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
