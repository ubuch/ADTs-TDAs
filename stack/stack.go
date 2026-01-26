package stack

type Stack[T any] interface {

	// IsEmpty returns true if the stack has no elements pushed, or false otherwise.
	IsEmpty() bool

	// SeeTop returns the stack's top value. Panics with the message "The stack is empty" if empty.
	Peek() T

	// Push adds a new element on top of the stack.
	Push(T)

	// Pop removes the top element from the stack. If the stack is not empty, it returns its value.
	// Panics with the message "The stack is empty" if empty.
	Pop() T
}
