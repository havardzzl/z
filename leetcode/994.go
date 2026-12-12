package leetcode

func orangesRotting(grid [][]int) int {
	rots := map[[2]int]bool{}
	fresh := map[[2]int]bool{}
	for i := range grid {
		for j := range grid[i] {
			switch grid[i][j] {
			case 1:
				fresh[[2]int{i, j}] = true
			case 2:
				rots[[2]int{i, j}] = true
			}
		}
	}
	ans := 0
	for {
		rotted := [][2]int{}
		for p := range fresh {
			ps := [][2]int{{p[0] + 1, p[1]}, {p[0] - 1, p[1]}, {p[0], p[1] + 1}, {p[0], p[1] - 1}}
			for _, np := range ps {
				if rots[np] {
					rotted = append(rotted, p)
					break
				}
			}
		}
		if len(rotted) == 0 {
			break
		}
		for _, p := range rotted {
			delete(fresh, p)
			rots[p] = true
		}
		ans++
	}
	if len(fresh) > 0 {
		return -1
	}
	return ans
}
