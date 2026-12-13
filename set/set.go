package main

import "fmt"

type Set[T comparable] map[T]struct{}

func (s Set[T]) Add(v T) {
	s[v] = struct{}{}
}

func (s Set[T]) Contains(v T) bool {
	_, ok := s[v]
	return ok
}

func (s Set[T]) Remove(v T) {
	delete(s, v)
}

func main() {
	langs := Set[string]{}
	langs.Add("go")
	langs.Add("rust")
	fmt.Println(len(langs), langs.Contains("go"))
	fmt.Println(langs)

	langs.Remove("rust")
	fmt.Println(len(langs), langs.Contains("rust"))
}
