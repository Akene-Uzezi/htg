package main

import (
	"container/ring"
	"fmt"
)

func main() {
	r := ring.New(5)

	for i := range r.Len() {
		r.Value = i * 10
		r = r.Next()
	}

	r = r.Next()
	fmt.Println(r.Value)

	r = r.Prev()
	fmt.Println(r.Value)

	r = r.Move(2)

	r.Do(func(v any) {
		fmt.Print(v, " ")
	})
}
