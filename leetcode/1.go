package leetcode

func twoSum2(nums []int, target int) []int {
	m := map[int]int{}
	for i, c := range nums {
		left := target - c
		if v, ok := m[left]; ok {
			return []int{v, i}
		}
		m[c] = i
	}
	return nil
}
