package dictionary

import (
	ADTStack "adts/stack"
	"golang.org/x/exp/constraints"
)

type bstNode[K constraints.Ordered, V comparable] struct {
	key   K
	value V
	left  *bstNode[K, V]
	right *bstNode[K, V]
}

type binarySearchTree[K constraints.Ordered, V comparable] struct {
	root *bstNode[K, V]
	size int
}

func createBstNode[K constraints.Ordered, V comparable](key K, value V) *bstNode[K, V] {
	node := new(bstNode[K, V])
	node.key = key
	node.value = value
	return node
}

func CreateBST[K constraints.Ordered, V comparable]() OrderedDictionary[K, V] {
	return &binarySearchTree[K, V]{}

}

func (bst *binarySearchTree[K, V]) Put(key K, value V) {
	nodePointer, found := bst.findNode(key)
	if found {
		(*nodePointer).value = value
	} else {
		*nodePointer = createBstNode(key, value)
		bst.size++
	}
}

func (bst *binarySearchTree[K, V]) Contains(key K) bool {
	_, found := bst.findNode(key)
	return found
}

func (bst *binarySearchTree[K, V]) Get(key K) V {
	nodePointer, found := bst.findNode(key)
	if !found {
		panic(KEY_ERROR)
	}
	return (*nodePointer).value
}

func (bst *binarySearchTree[K, V]) Delete(key K) V {
	nodePointer, found := bst.findNode(key)
	if !found {
		panic(KEY_ERROR)
	}
	deletedValue := (*nodePointer).value
	if (*nodePointer).left == nil && (*nodePointer).right == nil {
		*nodePointer = nil
	} else if (*nodePointer).left != nil && (*nodePointer).right == nil {
		*nodePointer = (*nodePointer).left
	} else if (*nodePointer).left == nil && (*nodePointer).right != nil {
		*nodePointer = (*nodePointer).right
	} else {
		successorPointer := bst.findInOrderSuccessor(nodePointer)
		(*nodePointer).key = (*successorPointer).key
		(*nodePointer).value = (*successorPointer).value
		if (*successorPointer).right != nil {
			*successorPointer = (*successorPointer).right
		} else {
			*successorPointer = nil
		}
	}
	bst.size--
	return deletedValue
}

func (bst *binarySearchTree[K, V]) Size() int {
	return bst.size
}

func (bst *binarySearchTree[K, V]) Iterate(visit func(key K, value V) bool) {
	bst.RangeIterate(nil, nil, visit)
}

func (bst *binarySearchTree[K, V]) Iterator() DictionaryIterator[K, V] {
	return bst.RangeIterator(nil, nil)
}

func (bst *binarySearchTree[K, V]) RangeIterate(from *K, to *K, visit func(key K, value V) bool) {
	bst.iterateAux(from, to, bst.root, visit)
}

func (bst *binarySearchTree[K, V]) RangeIterator(from *K, to *K) DictionaryIterator[K, V] {
	iterator := new(bstIterator[K, V])
	iterator.stack = ADTStack.CreateDynamicStack[*bstNode[K, V]]()
	iterator.from, iterator.to = from, to
	current := bst.root
	for current != nil {
		if from == nil || current.key >= *from {
			iterator.stack.Push(current)
			current = current.left
		} else {
			current = current.right
		}
	}
	return iterator
}

// findNode searches for a key in the binary search tree.
//
// It returns a double pointer (**bstNode) pointing to the node that contains
// the given key if it exists, or to the position where the node should be
// inserted if it does not.
//
// The boolean result indicates whether the key was found.
//
// The use of a double pointer allows callers to easily insert, replace,
// or remove nodes by directly modifying the tree structure without
// needing special cases for the root or child nodes.
func (bst *binarySearchTree[K, V]) findNode(key K) (**bstNode[K, V], bool) {
	currentPointer := &bst.root
	for *currentPointer != nil {
		if (*currentPointer).key == key {
			return currentPointer, true
		} else if (*currentPointer).key > key {
			currentPointer = &((*currentPointer).left)
		} else {
			currentPointer = &((*currentPointer).right)
		}
	}
	return currentPointer, false
}

// findInOrderSuccessor returns a pointer to the pointer that references the
// in-order successor of the given node.
//
// The in-order successor is defined as the node with the smallest key in the
// right subtree of the given node.
//
// The function receives a double pointer so it can return not only the successor
// node itself, but also the exact location in the tree where it is referenced.
// This is especially useful for delete operations, where the successor node
// must be removed or replaced efficiently without needing to track its parent.
func (bst *binarySearchTree[K, V]) findInOrderSuccessor(current **bstNode[K, V]) **bstNode[K, V] {
	current = &((*current).right)
	for (*current).left != nil {
		current = &((*current).left)
	}
	return current
}

func (bst *binarySearchTree[K, V]) iterateAux(from *K, to *K, node *bstNode[K, V], visit func(key K, value V) bool) bool {
	if node == nil {
		return true
	}
	if from == nil || node.key > *from {
		if !bst.iterateAux(from, to, node.left, visit) {
			return false
		}
	}
	if (from == nil || node.key >= *from) && (to == nil || node.key <= *to) {
		if !visit(node.key, node.value) {
			return false
		}
	}
	if to == nil || node.key < *to {
		if !bst.iterateAux(from, to, node.right, visit) {
			return false
		}
	}
	return true
}
