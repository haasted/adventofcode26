package collect

import "fmt"

func LastN[T any](items []T, N int) []T {
	return items[max(len(items)-N, 0):]
}

func GetOnlyElement[T any](items []T) T {
	if len(items) != 1 {
		panic(fmt.Sprintf("Unexpected length %d", len(items)))
	}

	return items[0]
}
