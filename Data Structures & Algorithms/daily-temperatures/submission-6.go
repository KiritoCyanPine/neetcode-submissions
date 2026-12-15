import (
	"runtime"
)

func init() {
	runtime.GC()
}

func dailyTemperatures(temperatures []int) []int {
	res := make([]int, len(temperatures))
	// before push compare with top stack item
	// if greater -> pop all items until temp <= next top
	// else -> push 
	s := make([][2]int, len(temperatures))
	for i, temp := range temperatures {
		/* safeguards for first item 
		+ if cheking with length 0 
		+ if greater -> pop all items until temp <= next top
		*/
		if i!=0 || (len(s) > 0 &&temp > s[len(s)-1][0] ){

			for len(s)!=0 && s[len(s)-1][0] < temp {
				res[s[len(s)-1][1]] = i-s[len(s)-1][1]
				s = s[:len(s)-1]
			}
		}
		

		s = append(s, [2]int{temp, i})
	}

	return res
}


