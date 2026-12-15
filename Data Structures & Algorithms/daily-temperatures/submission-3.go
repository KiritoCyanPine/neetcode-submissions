
func dailyTemperatures(temperatures []int) []int {
	res := make([]int, len(temperatures))

	type day struct {
		temp int
		index int
	}

	// before push compare with top stack item
	// if greater -> pop all items until temp <= next top
	// else -> push 
	s := make([]day, 0)


	for i, temp := range temperatures {
		if i == 0 {
			s = append(s, day{temp, i})
			continue
		}

		if temp <= s[len(s)-1].temp {
			s = append(s, day{temp, i})
			continue
		} 

		// if greater -> pop all items until temp <= next top
		for len(s)!=0 && s[len(s)-1].temp < temp {
			cur := s[len(s)-1]
			s = s[:len(s)-1]
			res[cur.index] = i-cur.index
		}

		s = append(s, day{temp, i})
	}

	return res
}


