package leetcode

func maxSubArray(nums []int) int {
	n := len(nums)
	dp := make([]int, n)
	ans := nums[0]
	dp[0] = nums[0]
	for i := 1; i < n; i++ {
		dp[i] = max(nums[i], dp[i-1]+nums[i])
		ans = max(ans, dp[i])
	}
	return ans
}
