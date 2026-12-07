package collect

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPermutation(t *testing.T) {
	count := 0
	for range Permute([]int{1, 2, 3, 4, 5}, 3) {
		count++
	}

	assert.Equal(t, 125, count)
}

func TestIndexGenerator(t *testing.T) {
	input := []string{"a", "b", "c"}

	fn := createIndexGenerator(input, 2)

	for _, v := range []string{"aa", "ab", "ac", "ba", "bb", "bc", "ca", "cb", "cc", "aa"} {
		overflow, res := fn()
		assert.Equal(t, v, strings.Join(res, ""))

		if v == "cc" {
			assert.True(t, overflow)
		} else {
			assert.False(t, overflow)
		}
	}
}
