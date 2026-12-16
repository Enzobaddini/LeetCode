package rotatedsortedarray

import (
	"fmt"
	"testing"
)

func TestRotatedSortedArray(t *testing.T) {
	tests := []struct {
		nums   []int
		target int
		answer int
	}{
		{[]int{4, 5, 6, 7, 0, 1, 2}, 0, 4},
		{[]int{4, 5, 6, 7, 0, 1, 2}, 3, -1},
		{[]int{1}, 0, -1},
	}
	for i, tt := range tests {
		t.Run(fmt.Sprintf("case_%d", i), func(t *testing.T) {
			result := search(tt.nums, tt.target)
			if result != tt.answer {
				t.Errorf("Result = %d, want %d", result, tt.answer)
			}
		})
	}
}
