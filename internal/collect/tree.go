package collect

import "cmp"

const left = 0
const right = 1

type TreeNode[T cmp.Ordered, U any] struct {
	Key      T
	Value    U
	children []*TreeNode[T, U]
}

func CreateTree[T cmp.Ordered, U any](firstKey T, firstValue U) *TreeNode[T, U] {
	return &TreeNode[T, U]{
		Key:      firstKey,
		Value:    firstValue,
		children: []*TreeNode[T, U]{nil, nil}, // [0] Left [1] Right
	}
}

func (n *TreeNode[T, U]) Walk(yield func(T, *U) bool) {
	if n == nil {
		return
	}

	if !yield(n.Key, &n.Value) {
		return
	}

	for _, c := range n.children {
		c.Walk(yield)
	}
}

// Inserts the new key. Returns false if they key was already present and no
// changes were made to the tree
func (n *TreeNode[T, U]) Insert(newkey T, value U) bool {
	if newkey == n.Key {
		return false
	}

	// TODO Consolidate into a single path?
	idx := left
	if newkey > n.Key {
		idx = right
	}

	if n.children[idx] == nil {
		n.children[idx] = CreateTree(newkey, value)
		return true
	}

	return n.children[idx].Insert(newkey, value)
}
