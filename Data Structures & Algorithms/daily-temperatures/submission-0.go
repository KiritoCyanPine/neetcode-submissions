type ms struct {
	val int
	idx int
}

func dailyTemperatures(temperatures []int) []int {
	res := make([]int, len(temperatures), len(temperatures))

	var s Stack[ms]
	// before push compare with top stack item
	// if greater -> pop all items until temp <= next top
	// else -> push 
	for i, temp := range temperatures {
		if i == 0 {
			s.Push(ms{temp, i})
			continue
		}

		if temp <= s.Peek().val {
			s.Push(ms{temp, i})
			continue
		} 

		fmt.Println("here")
		// if greater -> pop all items until temp <= next top
		for s.Peek().val < temp && !s.IsEmpty() {
			cur := s.Pop()
			res[cur.idx] = i-cur.idx
		}

		s.Push(ms{temp, i})
	}

	return res
}



// Stack is a generic LIFO data structure.
type Stack[T any] struct {
	items []T
}

// Push adds one or more elements to the top of the stack.
func (s *Stack[T]) Push(items ...T) {
	s.items = append(s.items, items...)
}

// Pop removes and returns the top element. Returns false if empty.
func (s *Stack[T]) Pop() T {
	var zero T
	if len(s.items) == 0 {
		return zero
	}

	idx := len(s.items) - 1
	item := s.items[idx]
	s.items[idx] = zero // Avoid memory leaks when T contains pointers
	s.items = s.items[:idx]

	return item
}

// Peek returns the top element without removing it. Returns false if empty.
func (s *Stack[T]) Peek() T {
	if len(s.items) == 0 {
		var zero T
		return zero
	}
	return s.items[len(s.items)-1]
}

// Len returns the number of elements in the stack.
func (s *Stack[T]) Len() int {
	return len(s.items)
}

// IsEmpty returns true if the stack has no elements.
func (s *Stack[T]) IsEmpty() bool {
	return len(s.items) == 0
}