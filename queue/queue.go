package queue

type Queue[T any] interface {

	// IsEmpty returns true if the queue has no elements enqueued, or false otherwise
	IsEmpty() bool

	// Peek returns the value of the first element in the queue.
	// Panics with the message "The queue is empty" if empty.
	Peek() T

	// Enqueue adds a new element to the end of the queue
	Enqueue(T)

	// Dequeue removes the first element from the queue and returns its value.
	// Panics with the message "The queue is empty" if empty.
	Dequeue() T
}
