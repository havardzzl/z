package leetcode

func reverseList(head *ListNode) *ListNode {
	if head == nil {
		return head
	}
	cur := head
	nxt := cur.Next
	for nxt != nil {
		tmp := nxt.Next
		nxt.Next = cur
		cur, nxt = nxt, tmp
	}
	head.Next = nil
	return cur
}
