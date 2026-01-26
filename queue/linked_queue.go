package queue

const PANIC_MSG = "The queue is empty"

type queueNode[T any] struct {
	data T
	next *queueNode[T]
}

type linkedQueue[T any] struct {
	first *queueNode[T]
	last  *queueNode[T]
}

func CreateLinkedQueue[T any]() Queue[T] {
	queue := new(linkedQueue[T])
	queue.first = nil
	queue.last = nil
	return queue
}

func createNode[T any](data T) *queueNode[T] {
	node := new(queueNode[T])
	node.data = data
	node.next = nil
	return node
}

func (queue *linkedQueue[T]) IsEmpty() bool {
	return queue.first == nil
}

func (queue *linkedQueue[T]) Peek() T {
	if queue.IsEmpty() {
		panic(PANIC_MSG)
	}
	return queue.first.data
}

func (queue *linkedQueue[T]) Enqueue(elem T) {
	newNode := createNode(elem)
	if queue.IsEmpty() {
		queue.first = newNode
	} else {
		queue.last.next = newNode
	}
	queue.last = newNode
}

func (queue *linkedQueue[T]) Dequeue() T {
	if queue.IsEmpty() {
		panic(PANIC_MSG)
	}
	value := queue.first.data
	queue.first = queue.first.next
	if queue.IsEmpty() {
		queue.last = nil
	}
	return value
}
