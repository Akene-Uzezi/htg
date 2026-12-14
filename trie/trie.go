package main

import "fmt"

type Node struct {
	Children map[rune]*Node
	Terminal bool
}

type Trie struct {
	Root *Node
}

func NewNode() *Node {
	return &Node{Children: map[rune]*Node{}}
}

func NewTrie() *Trie {
	return &Trie{
		Root: NewNode(),
	}
}

func (t *Trie) Insert(w string) {
	n := t.Root
	for _, letter := range w {
		next, ok := n.Children[letter]
		if !ok {
			next = NewNode()
			n.Children[letter] = next
		}
		n = next
	}
	n.Terminal = true
}

func (t *Trie) Walk(s string) *Node {
	n := t.Root
	for _, letter := range s {
		next, ok := n.Children[letter]
		if !ok {
			return nil
		}
		n = next
	}
	return n
}

func (t *Trie) HasPrefix(prefix string) bool {
	return t.Walk(prefix) != nil
}

func (t *Trie) WithPrefix(prefix string) []string {
	start := t.Walk(prefix)
	if start == nil {
		return nil
	}

	var found []string
	var collect func(n *Node, word string)

	collect = func(n *Node, word string) {
		if n.Terminal {
			found = append(found, word)
		}

		for letter, child := range n.Children {
			collect(child, word+string(letter))
		}
	}
	collect(start, prefix)

	return nil
}

func (t *Trie) Contains(w string) bool {
	n := t.Walk(w)
	return n != nil && n.Terminal
}

func main() {
	t := NewTrie()
	for _, word := range []string{"car", "cat", "cart", "dog"} {
		t.Insert(word)
	}
	fmt.Println(t.Contains("car"))
	fmt.Println(t.Contains("ca"))
	fmt.Println(t.HasPrefix("ca"))
	fmt.Println(t.WithPrefix("ca"))
	fmt.Println(t.WithPrefix("do"))
	fmt.Println(t.WithPrefix("z"))
}
