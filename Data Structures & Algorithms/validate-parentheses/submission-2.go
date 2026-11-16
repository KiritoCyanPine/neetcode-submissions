type stack struct {
	arr []rune
}

func (s *stack) push(char rune) {
	s.arr = append(s.arr, char)
}

func (s *stack) pop() (rune, bool) {
	if s.isEmpty() {
		return '_', false
	}

	val := s.arr[len(s.arr)-1]
	s.arr = s.arr[:len(s.arr)-1]
	return val, true
}


func (s *stack) isEmpty() bool {
	if len(s.arr) == 0 {
		return true
	}

	return false
}

func (s *stack) peek() (rune, bool) {
	if s.isEmpty() {
		return '_', false
	}

	return s.arr[len(s.arr)-1], true
}

var mapper = map[rune]rune {
	']': '[',
	'}': '{',
	')': '(',
}

func isValid(s string) bool {
	stk := &stack{
    	arr: make([]rune, 0, len(s)), 	
	}
    for _, char := range s{
		if char == '[' || char == '(' || char == '{'{
			stk.push(char)
			continue
		}

		actual, isNotEmpty := stk.pop()
		if !isNotEmpty {
			return false
		}

		if mapper[char] != actual {
			return false
		}
	}

	return stk.isEmpty()
}
