package collect

import (
	"iter"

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

// Feel like I already did this one on day 4...

// type tmpt func(int, tmpt)

// func tmp(max int, next tmpt) tmpt {
// 	return func(i int, t tmpt) {
// 		println(i)
// 		if next != nil {
// 			next(max+1, nil)
// 		}
// 	}
// }
