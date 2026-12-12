package leetcode

func maxProfit4(prices []int) int {
	n := len(prices)
	maxQ := make([]int, n)
	for i := n - 1; i >= 0; i-- {
		if i == n-1 {
			maxQ[i] = prices[i]
		} else {
			maxQ[i] = max(prices[i], maxQ[i+1])
		}
	}
	ans := 0
	for i, p := range prices {
		if i < n-1 {
			ans = max(ans, maxQ[i+1]-p)
		}
	}
	return ans
}
