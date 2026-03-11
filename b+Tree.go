package main

import "fmt"

type Node struct {
	leaf     bool
	keys     []int
	children []*Node
	values   []int
	next     *Node
}

type BPlusTree struct {
	root  *Node
	order int
}

func NewBPlusTree(order int) *BPlusTree {
	return &BPlusTree{
		root:  &Node{leaf: true},
		order: order,
	}
}

func (t *BPlusTree) Search(key int) (int, bool) {

	n := t.root

	for !n.leaf {
		i := 0
		for i < len(n.keys) && key >= n.keys[i] {
			i++
		}
		n = n.children[i]
	}

	for i, k := range n.keys {
		if k == key {
			return n.values[i], true
		}
	}

	return 0, false
}

func (t *BPlusTree) Insert(key, value int) {

	r := t.root

	if len(r.keys) == t.order-1 {

		newRoot := &Node{
			leaf:     false,
			children: []*Node{r},
		}

		t.split(newRoot, 0)
		t.root = newRoot
	}

	t.insert(r, key, value)
}

func (t *BPlusTree) insert(n *Node, key, value int) {

	if n.leaf {

		i := 0
		for i < len(n.keys) && n.keys[i] < key {
			i++
		}

		n.keys = append(n.keys, 0)
		n.values = append(n.values, 0)

		copy(n.keys[i+1:], n.keys[i:])
		copy(n.values[i+1:], n.values[i:])

		n.keys[i] = key
		n.values[i] = value

		return
	}

	i := 0
	for i < len(n.keys) && key >= n.keys[i] {
		i++
	}

	if len(n.children[i].keys) == t.order-1 {

		t.split(n, i)

		if key >= n.keys[i] {
			i++
		}
	}

	t.insert(n.children[i], key, value)
}

func (t *BPlusTree) split(parent *Node, i int) {

	n := parent.children[i]
	mid := t.order / 2

	newNode := &Node{leaf: n.leaf}

	if n.leaf {

		newNode.keys = append(newNode.keys, n.keys[mid:]...)
		newNode.values = append(newNode.values, n.values[mid:]...)

		n.keys = n.keys[:mid]
		n.values = n.values[:mid]

		newNode.next = n.next
		n.next = newNode

		parent.keys = append(parent.keys, newNode.keys[0])

	} else {

		parentKey := n.keys[mid]

		newNode.keys = append(newNode.keys, n.keys[mid+1:]...)
		newNode.children = append(newNode.children, n.children[mid+1:]...)

		n.keys = n.keys[:mid]
		n.children = n.children[:mid+1]

		parent.keys = append(parent.keys, parentKey)
	}

	parent.children = append(parent.children[:i+1],
		append([]*Node{newNode}, parent.children[i+1:]...)...)
}

func (t *BPlusTree) Print() {

	n := t.root

	for !n.leaf {
		n = n.children[0]
	}

	for n != nil {

		for _, k := range n.keys {
			fmt.Print(k, " ")
		}

		n = n.next
	}

	fmt.Println()
}

func main() {

	tree := NewBPlusTree(4)

	nums := []int{10, 20, 5, 6, 12, 30, 7, 17}

	for _, n := range nums {
		tree.Insert(n, n)
	}

	tree.Print()

	v, ok := tree.Search(12)

	if ok {
		fmt.Println("Found:", v)
	}
}
