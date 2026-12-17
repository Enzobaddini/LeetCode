package longestarithmetic

import (
	"fmt"
	"testing"
)

func TestLongestArithmetic(t *testing.T) {
	tests := []struct {
		nums   []int
		answer int
	}{
		{[]int{9, 7, 5, 10, 1}, 5},
		{[]int{1, 2, 6, 7}, 3},
	}
	for i, tt := range tests {
		t.Run(fmt.Sprintf("case_%d", i), func(t *testing.T) {
			result := longestArithmetic(tt.nums)
			if result != tt.answer {
				t.Errorf("Result = %d, want %d", result, tt.answer)
			}
		})
	}
}
