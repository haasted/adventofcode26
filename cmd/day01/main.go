package main

import (
	"cmp"
	"slices"
	"strconv"

	"github.com/haasted/adventofcode26/internal/assertions"
	"github.com/haasted/adventofcode26/internal/collect"
	"github.com/haasted/adventofcode26/internal/io"

	"github.com/samber/lo"
)

type gizmo struct {
	key   string
	count int
}

func main() {
	in := io.LoadInput()

	counts := make(map[string]int)
	for _, id := range in {
		counts[id]++
	}

	list := lo.MapToSlice(counts, func(id string, count int) gizmo {
		return gizmo{id, count}
	})

	slices.SortFunc(list, func(a, b gizmo) int {
		return cmp.Compare(b.count, a.count)
	})

	result1 := multiplyGizmoKeys(list[0:3])
	result2 := multiplyGizmoKeys(collect.LastN(list, 3))

	println("result 1", result1)
	println("result 2", result2)
}

func multiplyGizmoKeys(gizmos []gizmo) (i int) {
	return lo.Reduce(gizmos, func(product int, item gizmo, index int) int {
		key, err := strconv.Atoi(item.key)
		assertions.NoErr(err)

		return product * key
	}, 1)
}
