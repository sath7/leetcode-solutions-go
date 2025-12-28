package main

import "fmt"

type MyStack struct {
	q2 []int
}

func Constructor() MyStack {
	return MyStack{
		q2: []int{},
	}
}

func (this *MyStack) Push(x int) {
	this.q2 = append(this.q2,x)
}

func (this *MyStack) Pop() int {
	if len(this.q2) != 0 {
		return this.q2[len(this.q2) -1]
		}
return 0
}

func (this *MyStack) Top() int {
	if len(this.q2) != 0 {
		return this.q2[len(this.q2) -1]
	}

	return 0
}

func (this *MyStack) Empty() bool {
	if len(this.q2) == 0 {
		return true
	
	} 
		return false
	

}

func main() {
	stack := Constructor()

	fmt.Println("Empty:", stack.Empty())

	stack.Push(12)
	stack.Push(34)
	stack.Push(69)

	fmt.Println("Top",stack.Top())
	fmt.Println("Pop",stack.Pop())
	fmt.Println("Pop",stack.Pop())

	fmt.Println("Empty",stack.Empty())

}







