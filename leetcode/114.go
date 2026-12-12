package leetcode

func flatten(root *TreeNode) {
	cur := &TreeNode{}

	var search func(node *TreeNode)
	search = func(node *TreeNode) {
		if node == nil {
			return
		}
		tmp := node.Right
		cur.Right = node
		cur = node
		search(node.Left)
		node.Left = nil
		search(tmp)
	}
	search(root)
}
