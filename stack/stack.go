package main

import "fmt"

type Stack []int

func (s *Stack) Push(v int) {
	*s = append(*s, v)
}

func (s *Stack) Pop() (int, bool) {
	if len(*s) == 0 {
		return 0, false
	}
	v := (*s)[len(*s)-1]
	*s = (*s)[:len(*s)-1]
	return v, true
}

func (s Stack) Peek() (int, bool) {
	if len(s) == 0 {
		return 0, false
	}
	return s[len(s)-1], true
}

func main() {
	var s Stack
	s.Push(4)
	s.Push(3)
	s.Push(2)

	fmt.Println(s)
	v, _ := s.Pop()
	fmt.Println(v)
	fmt.Println(s)
}
