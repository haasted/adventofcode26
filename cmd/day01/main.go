package main

import (
	"cmp"
	"slices"
	"strconv"

	"github.com/haasted/adventofcode26/internal/io"

	"github.com/samber/lo"
)

type gizmo struct {
	key   string
	count int
}

func (g gizmo) keyAsInt() (i int) {
	i, err := strconv.Atoi(g.key)
	if err != nil {
		panic(err)
	}

	return
}

func main() {
	var (
		in = io.LoadInput()
		m  = make(map[string]int)
	)

	for _, id := range in {
		m[id]++
	}

	list := lo.MapToSlice(m, func(id string, count int) gizmo {
		return gizmo{id, count}
	})

	slices.SortFunc(list, func(a, b gizmo) int {
		return cmp.Compare(b.count, a.count)
	})

	println("Result", list[0].keyAsInt()*list[1].keyAsInt()*list[2].keyAsInt())
}
