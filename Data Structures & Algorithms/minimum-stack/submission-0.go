type MinStack struct {
	stack []int
	minTrack []int
}

func Constructor() MinStack {
	return MinStack{
		make([]int,0,0),
		make([]int,0,0),
	}
}

func (this *MinStack) Push(val int) {
	this.stack = append(this.stack, val)

	minEle := val
	if len(this.minTrack) != 0 && this.minTrack[len(this.minTrack)-1] < minEle{
		minEle = this.minTrack[len(this.minTrack)-1]
	}

	this.minTrack = append(this.minTrack, minEle)
}

func (this *MinStack) Pop() {
	if len(this.stack) == 0{
		panic("the stack is empty")
	}
	this.stack = this.stack[:len(this.stack)-1]
	this.minTrack = this.minTrack[:len(this.minTrack)-1]
}

func (this *MinStack) Top() int {
	if len(this.stack) == 0{
		panic("the stack is empty")
	}
	return this.stack[len(this.stack)-1]
}

func (this *MinStack) GetMin() int {
	if len(this.stack) == 0{
		panic("the stack is empty")
	}
	return this.minTrack[len(this.minTrack)-1]
}