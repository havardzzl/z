package leetcode

func generate(numRows int) [][]int {
	ans := [][]int{}
	tmp := []int{}
	for i := range numRows {
		if i == 0 {
			ans = append(ans, []int{1})
			continue
		}
		parts := []int{1}
		for j := 0; j < len(tmp)-1; j++ {
			parts = append(parts, tmp[j]+tmp[j+1])
		}
		parts = append(parts, 1)
		ans = append(ans, parts)
		tmp = parts
	}
	return ans
}
