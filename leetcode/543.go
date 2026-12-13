package leetcode

func diameterOfBinaryTree(root *TreeNode) int {
	// 返回 node 子树的最大链长
	var ans int
	var dfs func(*TreeNode) int
	dfs = func(node *TreeNode) int {
		if node == nil {
			return -1 // 对于叶子来说，链长就是 -1+1=0
		}
		lLen := dfs(node.Left) + 1  // 左子树最大链长+1
		rLen := dfs(node.Right) + 1 // 右子树最大链长+1
		ans = max(ans, lLen+rLen)   // 两条链拼成路径
		return max(lLen, rLen)      // 当前子树最大链长
	}

	dfs(root)
	return ans
}
