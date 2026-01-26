package stack

const INITIAL_CAPACITY int = 8
const INITIAL_SIZE int = 0
const RESIZE_FACTOR int = 2
const RESIZE_THRESHOLD int = 4
const PANIC_MSG string = "The stack is empty"

type dynamicStack[T any] struct {
	data     []T
	quantity int
}

func CreateDynamicStack[T any]() Stack[T] {
	stack := new(dynamicStack[T])
	stack.data = make([]T, INITIAL_CAPACITY)
	stack.quantity = INITIAL_SIZE
	return stack
}

func (stack *dynamicStack[T]) IsEmpty() bool {
	return stack.quantity == INITIAL_SIZE
}

func (stack *dynamicStack[T]) Peek() T {
	if stack.IsEmpty() {
		panic(PANIC_MSG)
	}
	return stack.data[stack.quantity-1]
}

func (stack *dynamicStack[T]) Push(elem T) {
	stack.data[stack.quantity] = elem
	stack.quantity++
	if stack.quantity == cap(stack.data) {
		newSize := cap(stack.data) * RESIZE_FACTOR
		stack.resize(newSize)
	}
}

func (stack *dynamicStack[T]) Pop() T {
	if stack.IsEmpty() {
		panic(PANIC_MSG)
	}
	stack.quantity--
	if cap(stack.data) > INITIAL_CAPACITY && stack.quantity <= cap(stack.data)/RESIZE_THRESHOLD {
		newSize := cap(stack.data) / RESIZE_FACTOR
		stack.resize(newSize)
	}
	return stack.data[stack.quantity]
}

func (stack *dynamicStack[T]) resize(size int) {
	newSlice := make([]T, size)
	copy(newSlice, stack.data)
	stack.data = newSlice
}
