package addtwonumbers

import "testing"

func buildList(values []int) *ListNode {
	dummy := &ListNode{}
	current := dummy

	for _, value := range values {
		current.Next = &ListNode{Val: value}
		current = current.Next
	}

	return dummy.Next
}

func AddTwoNumbers(t *testing.T) {

	l1 := buildList([]int{2, 4, 3})

	l2 := buildList([]int{5, 6, 4})

	expected := buildList([]int{7, 0, 8})

	result := addTwoNumbers(l1, l2)

	for result != nil && expected != nil {
		if result.Val != expected.Val {
			t.Fatalf("Expected %d, got %d", expected.Val, result.Val)
		}

		result = result.Next
		expected = expected.Next
	}

	if result != nil || expected != nil {
		t.Fatal("Lists have different lengths")
	}

}
