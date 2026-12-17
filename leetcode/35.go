package leetcode

func searchInsert(nums []int, target int) int {
	if len(nums) == 0 {
		return 0
	}
	if len(nums) == 1 {
		if target > nums[0] {
			return 1
		}
		return 0
	}
	mid := len(nums) / 2
	if target > nums[len(nums)/2] {
		return mid + 1 + searchInsert(nums[mid+1:], target)
	}
	return searchInsert(nums[:mid], target)
}
