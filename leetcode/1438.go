package leetcode

func longestSubarray2(nums []int, limit int) int {
	n := len(nums)
	ans := 1
	l, r := 0, 0
	maxQ, minQ := []int{0}, []int{0}
	for r < n-1 {
		r++
		for len(maxQ) > 0 && nums[maxQ[len(maxQ)-1]] <= nums[r] {
			maxQ = maxQ[:len(maxQ)-1]
		}
		maxQ = append(maxQ, r)
		for len(minQ) > 0 && nums[minQ[len(minQ)-1]] >= nums[r] {
			minQ = minQ[:len(minQ)-1]
		}
		minQ = append(minQ, r)
		for nums[maxQ[0]]-nums[minQ[0]] > limit {
			if maxQ[0] > minQ[0] {
				l = minQ[0] + 1
				minQ = minQ[1:]
			} else if maxQ[0] == minQ[0] {
				l = maxQ[0] + 1
				maxQ = maxQ[1:]
				minQ = minQ[1:]
			} else {
				l = maxQ[0] + 1
				maxQ = maxQ[1:]
			}
		}
		ans = max(ans, r-l+1)
	}
	return ans
}
