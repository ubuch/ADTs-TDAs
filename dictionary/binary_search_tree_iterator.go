package dictionary

import (
	ADTStack "adts/stack"
	"golang.org/x/exp/constraints"
)

type bstIterator[K constraints.Ordered, V comparable] struct {
	stack ADTStack.Stack[*bstNode[K, V]]
	from  *K
	to    *K
}

func (iterator *bstIterator[K, V]) HasNext() bool {
	return !iterator.stack.IsEmpty() && (iterator.to == nil || iterator.stack.Peek().key <= *iterator.to)
}

func (iterator *bstIterator[K, V]) Current() (K, V) {
	if !iterator.HasNext() {
		panic(ERROR_FINISHED_ITERATOR)
	}
	return iterator.stack.Peek().key, iterator.stack.Peek().value
}

func (iterator *bstIterator[K, V]) Next() {
	if !iterator.HasNext() {
		panic(ERROR_FINISHED_ITERATOR)
	}
	current := iterator.stack.Pop().right
	for current != nil {
		if (iterator.from == nil || current.key >= *iterator.from) && (iterator.to == nil || current.key <= *iterator.to) {
			iterator.stack.Push(current)
		}
		current = current.left
	}
}
