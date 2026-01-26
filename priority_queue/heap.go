package priority_queue

type heap[T any] struct {
	data []T
	cmp  func(T, T) int
}

func CreateHeap[T any](cmp func(T, T) int) PriorityQueue[T] {
	return CreateHeapFromSlice([]T{}, cmp)
}

func CreateHeapFromSlice[T any](items []T, cmp func(T, T) int) PriorityQueue[T] {
	heap := new(heap[T])
	heap.data = append([]T(nil), items...)
	heap.cmp = cmp
	heap.heapify()
	return heap
}

func (heap *heap[T]) IsEmpty() bool {
	return len(heap.data) == 0
}

func (heap *heap[T]) Enqueue(elem T) {
	heap.data = append(heap.data, elem)
	heap.upHeap(len(heap.data) - 1)
}

func (heap *heap[T]) Peek() T {
	if heap.IsEmpty() {
		panic(ERROR_EMPTY_QUEUE)
	}
	return heap.data[0]
}

func (heap *heap[T]) Dequeue() T {
	if heap.IsEmpty() {
		panic(ERROR_EMPTY_QUEUE)
	}
	max := heap.data[0]
	last := len(heap.data) - 1
	heap.data[0], heap.data[last] = heap.data[last], heap.data[0]
	heap.data = heap.data[:last]
	heap.downHeap(0)
	return max
}

func (heap *heap[T]) Size() int {
	return len(heap.data)
}

func HeapSort[T any](elements []T, cmp func(T, T) int) {
	heapifyAux(elements, cmp)
	for len(elements) > 1 {
		last := len(elements) - 1
		elements[0], elements[last] = elements[last], elements[0]
		elements = elements[:last]
		downHeapAux(elements, 0, len(elements), cmp)
	}
}

func (heap *heap[T]) upHeap(index int) {
	for index > 0 {
		parent := (index - 1) / 2
		if heap.cmp(heap.data[index], heap.data[parent]) <= 0 {
			return
		}
		heap.data[index], heap.data[parent] = heap.data[parent], heap.data[index]
		index = parent
	}
}

func (heap *heap[T]) downHeap(index int) {
	downHeapAux(heap.data, index, len(heap.data), heap.cmp)
}

func downHeapAux[T any](data []T, index int, heapSize int, cmp func(T, T) int) {
	for {
		leftChild := index*2 + 1
		if leftChild >= heapSize {
			return
		}
		larger := leftChild
		rightChild := leftChild + 1
		if rightChild < heapSize && cmp(data[rightChild], data[leftChild]) > 0 {
			larger = rightChild
		}
		if cmp(data[larger], data[index]) <= 0 {
			return
		}
		data[index], data[larger] = data[larger], data[index]
		index = larger
	}
}

func (heap *heap[T]) heapify() {
	heapifyAux(heap.data, heap.cmp)
}

func heapifyAux[T any](data []T, cmp func(T, T) int) {
	for index := len(data)/2 - 1; index >= 0; index-- {
		downHeapAux(data, index, len(data), cmp)
	}
}
