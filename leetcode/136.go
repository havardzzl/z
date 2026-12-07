package leetcode

func singleNumber(nums []int) int {
	var k int
	for i := range nums {
		k ^= nums[i]
	}
	return k
}
