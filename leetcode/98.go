package leetcode

import "math"

func isValidBST(root *TreeNode) bool {
	var dfs func(node *TreeNode, maxV, minV int) bool
	dfs = func(node *TreeNode, maxV, minV int) bool {
		if node == nil {
			return true
		}
		v := node.Val
		if v >= maxV || v <= minV {
			return false
		}
		return dfs(node.Left, node.Val, minV) && dfs(node.Right, maxV, node.Val)
	}
	return dfs(root, math.MaxInt, math.MinInt)
}
