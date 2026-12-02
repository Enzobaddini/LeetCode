package twosum

import (
	"testing"
)

func TestTwoSum(t *testing.T) {
	nums := []int{2, 7, 11, 13}
	target := 9

	result := twoSum(nums, target)

	if len(result) != 2 {
		t.Fatalf("Expected 2 indices, got %v", result)
	}

	if nums[result[0]]+nums[result[1]] != target {
		t.Errorf("Invalid result: %v", result)
	}
}
