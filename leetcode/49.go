package leetcode

import "slices"

func groupAnagrams(strs []string) [][]string {
	ans := [][]string{}
	m := map[string][]string{}
	for _, str := range strs {
		bs := []byte(str)
		slices.Sort(bs)
		if m[string(bs)] == nil {
			m[string(bs)] = []string{}
		}
		m[string(bs)] = append(m[string(bs)], str)
	}
	for _, ss := range m {
		ans = append(ans, ss)
	}
	return ans
}
