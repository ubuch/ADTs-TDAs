package list

type List[T any] interface {

	// IsEmpty returns true if the list has zero elements, or false otherwise.
	IsEmpty() bool

	// InsertFirst inserts an element at the beginning of the list.
	InsertFirst(T)

	// InsertLast inserts an element at the end of the list.
	InsertLast(T)

	// DeleteFirst deletes the element at the beginning of the list and returns its value.
	// Panics if the list is empty.
	DeleteFirst() T

	// PeekFirst returns the value of the first element on the list.
	// Panics if the list is empty.
	PeekFirst() T

	// PeekLast returns the value of the last element on the list.
	// Panics if the list is empty.
	PeekLast() T

	// Length returns the number of elements on the list
	Length() int

	// Iterate traverses the list, applying the visit function to each element in order.
	// Iteration stops when the end of the list is reached or if the function returns false.
	Iterate(visit func(T) bool)

	// Iterator returns a list iterator, allowing controlled access and manipulation.
	// The iterator is initialized positioned at the first element on the list.
	Iterator() ListIterator[T]
}
type ListIterator[T any] interface {

	// PeekCurrent returns the value of the element pointed by the iterator.
	// Panics if the iterator has already traversed all elements.
	PeekCurrent() T

	// HasNext returns true if there is another element to iterate over in the list.
	// Panics if the iterator has already traversed all elements.
	HasNext() bool

	// Next advances the iterator to the next element.
	// Panics if the iterator has already traversed all elements.
	Next()

	// Insert inserts an element at the iterator's current position.
	// The iterator points to the newly inserted element.
	Insert(T)

	// Delete removes the element at the iterator's current position and returns its value.
	// The iterator points to the next element.
	// Panics if the iterator has already traversed all elements.
	Delete() T
}
