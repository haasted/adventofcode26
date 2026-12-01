package collect

func LastN[T any](items []T, N int) []T {
	return items[max(len(items)-N, 0):]
}
