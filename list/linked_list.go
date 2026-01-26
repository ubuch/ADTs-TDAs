package list

type node[T any] struct {
	data T
	next *node[T]
}

type list[T any] struct {
	first  *node[T]
	last   *node[T]
	length int
}

func createNode[T any](data T, next *node[T]) *node[T] {
	node := new(node[T])
	node.data = data
	node.next = next
	return node
}

func CreateLinkedList[T any]() List[T] {
	return new(list[T])
}

func (list *list[T]) IsEmpty() bool {
	return list.length == 0
}

func (list *list[T]) InsertFirst(item T) {
	newFirst := createNode(item, list.first)
	list.first = newFirst
	if list.last == nil {
		list.last = newFirst
	}
	list.length++
}

func (list *list[T]) InsertLast(item T) {
	newLast := createNode(item, nil)
	if list.last == nil {
		list.first = newLast
	} else {
		list.last.next = newLast
	}
	list.last = newLast
	list.length++
}

func (list *list[T]) DeleteFirst() T {
	if list.IsEmpty() {
		panic(ERROR_EMPTY_LIST)
	}
	oldFirst := list.first
	if list.first == list.last {
		list.last = nil
	}
	list.first = list.first.next
	list.length--
	return oldFirst.data
}

func (list *list[T]) PeekFirst() T {
	if list.IsEmpty() {
		panic(ERROR_EMPTY_LIST)
	}
	return list.first.data
}

func (list *list[T]) PeekLast() T {
	if list.IsEmpty() {
		panic(ERROR_EMPTY_LIST)
	}
	return list.last.data
}

func (list *list[T]) Length() int {
	return list.length
}

func (list *list[T]) Iterate(visit func(T) bool) {
	currentNode := list.first
	for currentNode != nil {
		if !visit(currentNode.data) {
			return
		}
		currentNode = currentNode.next
	}
}

func (list *list[T]) Iterator() ListIterator[T] {
	iterator := new(iterator[T])
	iterator.list = list
	iterator.current = list.first
	iterator.previous = nil
	return iterator
}
