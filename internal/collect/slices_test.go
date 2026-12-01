package collect

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
	in := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}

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
