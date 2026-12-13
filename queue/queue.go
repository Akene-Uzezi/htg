package main

import "fmt"

type Queue []int

func (q *Queue) Push(v int) {
	*q = append(*q, v)
}

func (q *Queue) Pop() (int, bool) {
	if len(*q) == 0 {
		return 0, false
	}
	v := (*q)[0]
	*q = (*q)[1:]
	return v, true
}

func main() {
	var q Queue
	q.Push(2)
	q.Push(3)
	q.Push(4)

	fmt.Println(q)
	v, _ := q.Pop()
	fmt.Println(v)
	fmt.Println(q)
}
