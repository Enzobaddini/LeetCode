package addtwonumbers

type ListNode struct {
	Val  int
	Next *ListNode
}

func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
	l3 := &ListNode{}
	check := l3
	carry := 0

	for l1 != nil || l2 != nil || carry != 0 {
		num := carry

		if l1 != nil {
			num += l1.Val
			l1 = l1.Next
		}

		if l2 != nil {
			num += l2.Val
			l2 = l2.Next
		}

		check.Next = &ListNode{Val: (num % 10)}

		carry = num / 10

		check = check.Next
	}

	return l3.Next
}
