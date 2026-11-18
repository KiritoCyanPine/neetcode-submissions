type stack struct {
	arr []int
}

func (s *stack) push(number int) {
	s.arr = append(s.arr, number)
}

func (s *stack) pop() (int, bool) {
	if s.isEmpty() {
		return 0, false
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

func (s *stack) peek() (int, bool) {
	if s.isEmpty() {
		return 0, false
	}

	return s.arr[len(s.arr)-1], true
}

func evalRPN(tokens []string) int {

	s := stack{
		arr: make([]int, 0, (len(tokens)/2)+1),
	}

	// iterate through the tokens
	for _, token := range tokens {
		// if token is number -> push stack
		i, err := strconv.Atoi(token)
		if err == nil { 
			s.push(i)
		} else {
			// else  (its a operator)
			//. pop 2 numbers from stack 
			pop1,ok := s.pop(); 
			if !ok {
				panic("empty stack")
			}

			pop2,ok := s.pop();
			if !ok {
				panic("empty stack")
			}


			//. perform operaiotn
			val := performOperation(pop2, pop1, token)
			//. push to stack
			s.push(val)
		}
		
	}

	// get last value left in stack
	result,_ := s.pop()
	return result
}



func performOperation(a,b int, operation string) int {
	out := 0
	switch operation{
		case "+":
			out = a+b
		case "-":
			out = a-b
		case "*":
			out = a*b
		case "/":
			out = a/b
	}

	return out
}
