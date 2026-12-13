package leetcode

func maxAreaOfIsland(grid [][]int) int {
	m, n := len(grid), len(grid[0])
	ans := 0
	record := make([][]bool, m)
	for i := range record {
		record[i] = make([]bool, n)
	}
	ps := [][2]int{
		{0, 1},
		{0, -1},
		{1, 0},
		{-1, 0},
	}
	legalPos := func(p [2]int) bool {
		return p[0] >= 0 && p[0] < m && p[1] >= 0 && p[1] < n
	}
	flood := func(i, j int) int {
		points := [][2]int{{i, j}}
		ans := 0
		for len(points) > 0 {
			ans += len(points)
			newPoints := [][2]int{}
			for _, pt := range points {
				record[pt[0]][pt[1]] = true
				for _, p := range ps {
					npt := [2]int{pt[0] + p[0], pt[1] + p[1]}
					if legalPos(npt) && !record[npt[0]][npt[1]] && grid[npt[0]][npt[1]] == 1 {
						newPoints = append(newPoints, npt)
						record[npt[0]][npt[1]] = true
					}
				}
			}
			points = newPoints
		}
		return ans
	}
	for i := range grid {
		for j := range grid[i] {
			if grid[i][j] == 1 && !record[i][j] {
				ans = max(ans, flood(i, j))
			}
		}
	}
	return ans
}
