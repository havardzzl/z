package leetcode

import "math"

func maxProduct(nums []int) int {
	n := len(nums)
	pos := make([]int, n)
	neg := make([]int, n)
	ans := math.MinInt
	for i, c := range nums {
		if i == 0 {
			if c == 0 {
				pos[i], neg[i] = 0, 0
			} else if c < 0 {
				pos[i] = -11
				neg[i] = c
			} else {
				pos[i] = c
				neg[i] = 11
			}
			ans = c
		} else {
			if c < 0 {
				pos[i] = max(c, neg[i-1]*c)
				neg[i] = min(c, pos[i-1]*c)
			} else if c > 0 {
				pos[i] = max(c, pos[i-1]*c)
				neg[i] = min(c, neg[i-1]*c)
			} else {
				pos[i], neg[i] = 0, 0
			}
			ans = max(ans, pos[i], neg[i])
		}
	}
	return ans
}
