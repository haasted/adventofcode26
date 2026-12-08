package collect

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTree1(t *testing.T) {
	tree := CreateTree(20, "heps")

	tree.Insert(10, "")
	tree.Insert(30, "")

	assert.NotNil(t, tree.children[left])
	assert.NotNil(t, tree.children[right])

	tree.Insert(15, "")
	assert.NotNil(t, tree.children[left].children[right])

	count := 0
	tree.Walk(func(i int, s *string) bool {
		count++
		return true
	})

	assert.Equal(t, 4, count)
}

func TestTree2(t *testing.T) {
	tree := CreateTree(50, []int{})

	for range 100 {
		val := rand.IntN(100)
		tree.Insert(val, []int{})
	}

	tree.Walk(func(i1 int, i2 *[]int) bool {
		*i2 = append(*i2, 5)
		return false
	})

	tree.Walk(func(i1 int, i2 *[]int) bool {
		*i2 = append(*i2, 11)
		(*i2)[0] = 7
		return false
	})

	tree.Walk(func(i1 int, i2 *[]int) bool {
		fmt.Printf("%#v\n", i2)
		return false
	})
}

func TestTree3(t *testing.T) {
	tree := CreateTree(50, true)
	for range 100 {
		val := rand.IntN(100)
		tree.Insert(val, true)
	}

	tree.Walk(func(i int, b *bool) bool {
		*b = false
		return true
	})

	tree.Walk(func(i int, b *bool) bool {
		assert.False(t, *b)
		return true
	})

}

// func TestOperationsInsertion(t *testing.T) {
// 	mults := []int{1, 2, 3, 4, 5, 6}
// 	tree := CreateTree(50, mults)

// 	count := 0
// 	tree.Walk(func(k int, vals []int) bool {
// 		count++
// 		for _, val := range vals {
// 			if !tree.Insert(k*val, mults) {
// 				println(k*val, "already inserted")
// 				println(count)
// 			}
// 		}
// 		return count != 100
// 	})

// 	println(count)
// }
