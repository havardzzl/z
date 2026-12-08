package leetcode

func sortColors(nums []int) {
	p0 := 0
	for i, c := range nums {
		if c == 0 {
			nums[i], nums[p0] = nums[p0], nums[i]
			p0++
		}
	}
	n := len(nums)
	for i := p0; i < n; i++ {
		if nums[i] == 1 {
			nums[i], nums[p0] = nums[p0], nums[i]
			p0++
		}
	}
	for p0 < len(nums) {
		nums[p0] = 2
		p0++
	}
}
