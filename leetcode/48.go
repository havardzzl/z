package leetcode

func toPos(p [2]int, n int) [2]int {
	mid := n / 2
	row, col := p[0], p[1]
	if row >= mid && n%2 == 0 {
		row++
	}
	if col >= mid && n%2 == 0 {
		col++
	}
	return [2]int{col - mid, mid - row}
}

func toMatrix(p [2]int, n int) [2]int {
	mid := n / 2
	m0 := mid - p[1]
	m1 := p[0] + mid
	if n%2 == 0 && m0 > mid {
		m0--
	}
	if n%2 == 0 && m1 > mid {
		m1--
	}
	return [2]int{m0, m1}
}

func rotate2(matrix [][]int) {
	n := len(matrix)
	mid1 := n / 2
	mid2 := n / 2
	if n%2 == 1 {
		mid2++
	}
	for i := range mid1 {
		for j := range mid2 {
			p0 := toPos([2]int{i, j}, n)
			p1 := [2]int{p0[1], -p0[0]}
			p2 := [2]int{p1[1], -p1[0]}
			p3 := [2]int{p2[1], -p2[0]}
			m0 := toMatrix(p0, n)
			m1 := toMatrix(p1, n)
			m2 := toMatrix(p2, n)
			m3 := toMatrix(p3, n)
			matrix[m0[0]][m0[1]], matrix[m1[0]][m1[1]],
				matrix[m2[0]][m2[1]], matrix[m3[0]][m3[1]] =
				matrix[m3[0]][m3[1]], matrix[m0[0]][m0[1]],
				matrix[m1[0]][m1[1]], matrix[m2[0]][m2[1]]

		}
	}
}
