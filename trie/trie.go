package main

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

func main() {}
