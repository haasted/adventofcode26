package collect

import (
	"fmt"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
	in := lo.Range(10)

	tests := []struct {
		N        int
		expected []int
	}{
		{0, []int{}},
		{5, []int{5, 6, 7, 8, 9}},
		{1441, in},
	}

	for idx, tt := range tests {
		t.Run(fmt.Sprintf("%d", idx), func(t *testing.T) {
			assert.Equal(t, tt.expected, LastN(in, tt.N))
		})
	}
}

func TestGetOnlyElement(t *testing.T) {
	assert := assert.New(t)
	assert.Panics(func() {
		GetOnlyElement([]int{})
	})

	assert.Panics(func() {
		GetOnlyElement([]int{1, 2, 3})
	})

	assert.Equal(56, GetOnlyElement([]int{56}))
}
