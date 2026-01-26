package queue_test

import (
	ADTQueue "adts/queue"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEmptyQueue(t *testing.T) {
	queue := ADTQueue.CreateLinkedQueue[int]()
	require.True(t, queue.IsEmpty())
	require.PanicsWithValue(t, ADTQueue.PANIC_MSG, func() { queue.Peek() })
	require.PanicsWithValue(t, ADTQueue.PANIC_MSG, func() { queue.Dequeue() })
}

func TestPeek(t *testing.T) {
	queue := ADTQueue.CreateLinkedQueue[int]()
	queue.Enqueue(1)
	println(queue)
	require.EqualValues(t, 1, queue.Peek())
}

func TestEnqueueInt(t *testing.T) {
	queue := ADTQueue.CreateLinkedQueue[int]()

	queue.Enqueue(0)
	require.False(t, queue.IsEmpty())
	require.EqualValues(t, 0, queue.Peek())

	queue.Enqueue(2)
	require.False(t, queue.IsEmpty())
	require.EqualValues(t, 0, queue.Peek())

	queue.Enqueue(1)
	require.False(t, queue.IsEmpty())
	require.EqualValues(t, 0, queue.Peek())

	queue.Enqueue(5)
	require.False(t, queue.IsEmpty())
	require.EqualValues(t, 0, queue.Peek())
}

func TestDequeueIntEmpty(t *testing.T) {
	queue := ADTQueue.CreateLinkedQueue[int]()

	require.True(t, queue.IsEmpty())
	require.PanicsWithValue(t, ADTQueue.PANIC_MSG, func() { queue.Dequeue() })
}

func TestDequeueInt(t *testing.T) {
	queue := ADTQueue.CreateLinkedQueue[int]()
	queue.Enqueue(2)

	a := queue.Dequeue()
	require.True(t, queue.IsEmpty())
	require.PanicsWithValue(t, ADTQueue.PANIC_MSG, func() { queue.Dequeue() })
	require.EqualValues(t, 2, a)
}

func TestDequeueEnqueueInt(t *testing.T) {
	queue := ADTQueue.CreateLinkedQueue[int]()
	queue.Enqueue(2)
	queue.Dequeue()

	queue.Enqueue(1)
	require.False(t, queue.IsEmpty())
	require.EqualValues(t, 1, queue.Peek())

	a := queue.Dequeue()
	require.True(t, queue.IsEmpty())
	require.PanicsWithValue(t, ADTQueue.PANIC_MSG, func() { queue.Dequeue() })
	require.EqualValues(t, 1, a)
}

func TestDequeueMultipleInt(t *testing.T) {
	queue := ADTQueue.CreateLinkedQueue[int]()
	queue.Enqueue(0)
	queue.Enqueue(2)
	queue.Enqueue(5)
	require.EqualValues(t, 0, queue.Peek())

	a := queue.Dequeue()
	require.EqualValues(t, 2, queue.Peek())
	require.EqualValues(t, 0, a)

	b := queue.Dequeue()
	require.EqualValues(t, 5, queue.Peek())
	require.EqualValues(t, 2, b)

	c := queue.Dequeue()
	require.True(t, queue.IsEmpty())
	require.EqualValues(t, 5, c)

	require.PanicsWithValue(t, ADTQueue.PANIC_MSG, func() { queue.Dequeue() })
}

func TestEnqueueString(t *testing.T) {
	queue := ADTQueue.CreateLinkedQueue[string]()

	queue.Enqueue("Hello")
	require.False(t, queue.IsEmpty())
	require.EqualValues(t, "Hello", queue.Peek())

	queue.Enqueue("0")
	require.False(t, queue.IsEmpty())
	require.EqualValues(t, "Hello", queue.Peek())

	queue.Enqueue("Goodbye")
	require.False(t, queue.IsEmpty())
	require.EqualValues(t, "Hello", queue.Peek())

	queue.Enqueue("")
	require.False(t, queue.IsEmpty())
	require.EqualValues(t, "Hello", queue.Peek())
}

func TestDequeueString(t *testing.T) {
	queue := ADTQueue.CreateLinkedQueue[string]()

	require.PanicsWithValue(t, ADTQueue.PANIC_MSG, func() { queue.Dequeue() })

	queue.Enqueue("Hello")
	a := queue.Dequeue()
	require.True(t, queue.IsEmpty())
	require.PanicsWithValue(t, ADTQueue.PANIC_MSG, func() { queue.Dequeue() })
	require.EqualValues(t, "Hello", a)

	queue.Enqueue("0")
	queue.Enqueue("Hello")
	queue.Enqueue("")
	require.EqualValues(t, "0", queue.Peek())

	b := queue.Dequeue()
	require.EqualValues(t, "Hello", queue.Peek())
	require.EqualValues(t, "0", b)

	queue.Dequeue()
	require.EqualValues(t, "", queue.Peek())

	queue.Dequeue()
	require.True(t, queue.IsEmpty())

	require.PanicsWithValue(t, ADTQueue.PANIC_MSG, func() { queue.Dequeue() })
}

func TestEnqueueAny(t *testing.T) {
	queue := ADTQueue.CreateLinkedQueue[any]()

	queue.Enqueue(0)
	require.False(t, queue.IsEmpty())
	require.EqualValues(t, 0, queue.Peek())

	queue.Enqueue("Hello")
	require.False(t, queue.IsEmpty())
	require.EqualValues(t, 0, queue.Peek())

	queue.Enqueue(2)
	require.False(t, queue.IsEmpty())
	require.EqualValues(t, 0, queue.Peek())

	queue.Enqueue("")
	require.False(t, queue.IsEmpty())
	require.EqualValues(t, 0, queue.Peek())
}

func TestDequeueAny(t *testing.T) {
	queue := ADTQueue.CreateLinkedQueue[any]()

	require.PanicsWithValue(t, ADTQueue.PANIC_MSG, func() { queue.Dequeue() })

	queue.Enqueue(0)
	a := queue.Dequeue()
	require.True(t, queue.IsEmpty())
	require.PanicsWithValue(t, ADTQueue.PANIC_MSG, func() { queue.Dequeue() })
	require.EqualValues(t, 0, a)

	queue.Enqueue("Hello")
	queue.Enqueue(0)
	queue.Enqueue("")
	require.EqualValues(t, "Hello", queue.Peek())

	b := queue.Dequeue()
	require.EqualValues(t, 0, queue.Peek())
	require.EqualValues(t, "Hello", b)

	queue.Dequeue()
	require.EqualValues(t, "", queue.Peek())

	queue.Dequeue()
	require.True(t, queue.IsEmpty())

	require.PanicsWithValue(t, ADTQueue.PANIC_MSG, func() { queue.Dequeue() })
}

func TestEnqueueArray(t *testing.T) {
	queue := ADTQueue.CreateLinkedQueue[[2]int]()

	queue.Enqueue([2]int{26, 6})
	require.False(t, queue.IsEmpty())
	require.EqualValues(t, [2]int{26, 6}, queue.Peek())

	queue.Enqueue([2]int{1, 3})
	require.False(t, queue.IsEmpty())
	require.EqualValues(t, [2]int{26, 6}, queue.Peek())

	queue.Enqueue([2]int{})
	require.False(t, queue.IsEmpty())
	require.EqualValues(t, [2]int{26, 6}, queue.Peek())

	queue.Enqueue([2]int{42, 0})
	require.False(t, queue.IsEmpty())
	require.EqualValues(t, [2]int{26, 6}, queue.Peek())
}

func TestDequeueArray(t *testing.T) {
	queue := ADTQueue.CreateLinkedQueue[[2]int]()

	require.PanicsWithValue(t, ADTQueue.PANIC_MSG, func() { queue.Dequeue() })

	queue.Enqueue([2]int{})
	a := queue.Dequeue()
	require.True(t, queue.IsEmpty())
	require.PanicsWithValue(t, ADTQueue.PANIC_MSG, func() { queue.Dequeue() })
	require.EqualValues(t, [2]int{}, a)

	queue.Enqueue([2]int{1, 3})
	queue.Enqueue([2]int{})
	queue.Enqueue([2]int{42, 0})
	require.EqualValues(t, [2]int{1, 3}, queue.Peek())

	b := queue.Dequeue()
	require.EqualValues(t, [2]int{}, queue.Peek())
	require.EqualValues(t, [2]int{1, 3}, b)

	queue.Dequeue()
	require.EqualValues(t, [2]int{42, 0}, queue.Peek())

	queue.Dequeue()
	require.True(t, queue.IsEmpty())

	require.PanicsWithValue(t, ADTQueue.PANIC_MSG, func() { queue.Dequeue() })
}

func TestVolumenInt(t *testing.T) {
	queue := ADTQueue.CreateLinkedQueue[int]()

	for i := 0; i <= 10000; i++ {
		queue.Enqueue(i)
		require.EqualValues(t, 0, queue.Peek())
	}
	require.False(t, queue.IsEmpty())

	for i := 0; i <= 10000; i++ {
		require.EqualValues(t, i, queue.Peek())
		queue.Dequeue()
	}
	require.True(t, queue.IsEmpty())
	require.PanicsWithValue(t, ADTQueue.PANIC_MSG, func() { queue.Peek() })
}

func TestVolumenStr(t *testing.T) {
	queue := ADTQueue.CreateLinkedQueue[string]()

	for i := 0; i <= 10000; i++ {
		queue.Enqueue(strconv.Itoa(i))
		require.EqualValues(t, strconv.Itoa(0), queue.Peek())
	}
	require.False(t, queue.IsEmpty())

	for i := 0; i <= 10000; i++ {
		require.EqualValues(t, strconv.Itoa(i), queue.Peek())
		queue.Dequeue()
	}
	require.True(t, queue.IsEmpty())
	require.PanicsWithValue(t, ADTQueue.PANIC_MSG, func() { queue.Peek() })
}
