package list

type iterator[T any] struct {
	list     *list[T]
	current  *node[T]
	previous *node[T]
}

func (iterator *iterator[T]) PeekCurrent() T {
	if iterator.current == nil {
		panic(ERROR_ITERATOR)
	}
	return iterator.current.data
}

func (iterator *iterator[T]) HasNext() bool {
	return iterator.current != nil
}

func (iterator *iterator[T]) Next() {
	if !iterator.HasNext() {
		panic(ERROR_ITERATOR)
	}
	iterator.previous = iterator.current
	iterator.current = iterator.current.next
}

func (iterator *iterator[T]) Insert(item T) {
	newNode := createNode(item, iterator.current)
	if iterator.previous == nil {
		iterator.list.first = newNode
	} else {
		iterator.previous.next = newNode
	}
	iterator.current = newNode
	if iterator.current.next == nil {
		iterator.list.last = iterator.current
	}
	iterator.list.length++
}

func (iterator *iterator[T]) Delete() T {
	if !iterator.HasNext() {
		panic(ERROR_ITERATOR)
	}
	deletedNode := iterator.current
	if iterator.previous == nil {
		iterator.list.first = iterator.current.next
	} else {
		iterator.previous.next = iterator.current.next
	}
	if iterator.current.next == nil {
		iterator.list.last = iterator.previous
	}
	iterator.current = iterator.current.next
	iterator.list.length--
	return deletedNode.data
}
