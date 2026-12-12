package leetcode

func isValid(s string) bool {
	cs := []rune{}
	for _, c := range s {
		switch c {
		case '(', '[', '{':
			cs = append(cs, c)
		case ')':
			if len(cs) == 0 || cs[len(cs)-1] != '(' {
				return false
			}
			cs = cs[:len(cs)-1]
		case ']':
			if len(cs) == 0 || cs[len(cs)-1] != '[' {
				return false
			}
			cs = cs[:len(cs)-1]
		case '}':
			if len(cs) == 0 || cs[len(cs)-1] != '{' {
				return false
			}
			cs = cs[:len(cs)-1]
		}
	}
	return len(cs) == 0
}
