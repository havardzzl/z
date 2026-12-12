package leetcode

import (
	"sort"
)

func combinationSum(candidates []int, target int) [][]int {
	sort.Ints(candidates)
	ans := [][]int{}
	var dfs func(left int, parts []int, start int)
	dfs = func(left int, parts []int, start int) {
		if left == 0 {
			ans = append(ans, append([]int(nil), parts...))
		}
		for i, c := range candidates[start:] {
			if c > left {
				break
			}
			dfs(left-c, append(parts, c), i+start)
		}
	}
	dfs(target, []int{}, 0)
	return ans
}
