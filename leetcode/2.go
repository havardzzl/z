package leetcode

func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
	head := &ListNode{Next: &ListNode{}}
	cur := head
	var nxt *ListNode
	plus := 0
	for l1 != nil || l2 != nil {
		cur = cur.Next
		if l1 != nil {
			plus += l1.Val
			l1 = l1.Next
		}
		if l2 != nil {
			plus += l2.Val
			l2 = l2.Next
		}
		cur.Val, plus = plus%10, plus/10
		nxt = &ListNode{}
		cur.Next = nxt
	}
	if plus > 0 {
		nxt.Val = plus
	} else {
		cur.Next = nil
	}
	return head.Next
}
