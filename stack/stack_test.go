package stack_test

import (
	ADTStack "adts/stack"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEmptyStack(t *testing.T) {
	stack := ADTStack.CreateDynamicStack[int]()
	require.True(t, stack.IsEmpty())
	require.PanicsWithValue(t, "The stack is empty", func() { stack.Peek() })
	require.PanicsWithValue(t, "The stack is empty", func() { stack.Pop() })
}

func TestSeeTop(t *testing.T) {
	stack := ADTStack.CreateDynamicStack[int]()
	stack.Push(1)
	require.EqualValues(t, 1, stack.Peek())
}

func TestPushInt(t *testing.T) {
	stack := ADTStack.CreateDynamicStack[int]()

	stack.Push(0)
	require.False(t, stack.IsEmpty())
	require.EqualValues(t, 0, stack.Peek())

	stack.Push(2)
	require.False(t, stack.IsEmpty())
	require.EqualValues(t, 2, stack.Peek())

	stack.Push(0)
	require.False(t, stack.IsEmpty())
	require.EqualValues(t, 0, stack.Peek())

	stack.Push(5)
	require.False(t, stack.IsEmpty())
	require.EqualValues(t, 5, stack.Peek())
}

func TestPopIntEmpty(t *testing.T) {
	stack := ADTStack.CreateDynamicStack[int]()

	require.True(t, stack.IsEmpty())
	require.PanicsWithValue(t, "The stack is empty", func() { stack.Pop() })
}

func TestPopInt(t *testing.T) {
	stack := ADTStack.CreateDynamicStack[int]()
	stack.Push(2)

	a := stack.Pop()
	require.True(t, stack.IsEmpty())
	require.PanicsWithValue(t, "The stack is empty", func() { stack.Pop() })
	require.EqualValues(t, 2, a)
}

func TestPopPushInt(t *testing.T) {
	stack := ADTStack.CreateDynamicStack[int]()
	stack.Push(2)
	stack.Pop()

	stack.Push(1)
	require.False(t, stack.IsEmpty())
	require.EqualValues(t, 1, stack.Peek())

	a := stack.Pop()
	require.True(t, stack.IsEmpty())
	require.PanicsWithValue(t, "The stack is empty", func() { stack.Pop() })
	require.EqualValues(t, 1, a)
}

func TestPopMultipleInt(t *testing.T) {
	stack := ADTStack.CreateDynamicStack[int]()
	stack.Push(2)
	stack.Push(0)
	stack.Push(5)
	require.EqualValues(t, 5, stack.Peek())

	a := stack.Pop()
	require.EqualValues(t, 0, stack.Peek())
	require.EqualValues(t, 5, a)

	b := stack.Pop()
	require.EqualValues(t, 2, stack.Peek())
	require.EqualValues(t, 0, b)

	c := stack.Pop()
	require.True(t, stack.IsEmpty())
	require.EqualValues(t, 2, c)

	require.PanicsWithValue(t, "The stack is empty", func() { stack.Pop() })
}

func TestPushString(t *testing.T) {
	stack := ADTStack.CreateDynamicStack[string]()

	stack.Push("Hello")
	require.False(t, stack.IsEmpty())
	require.EqualValues(t, "Hello", stack.Peek())

	stack.Push("0")
	require.False(t, stack.IsEmpty())
	require.EqualValues(t, "0", stack.Peek())

	stack.Push("Hello")
	require.False(t, stack.IsEmpty())
	require.EqualValues(t, "Hello", stack.Peek())

	stack.Push("")
	require.False(t, stack.IsEmpty())
	require.EqualValues(t, "", stack.Peek())
}

func TestPopString(t *testing.T) {
	stack := ADTStack.CreateDynamicStack[string]()

	require.PanicsWithValue(t, "The stack is empty", func() { stack.Pop() })

	stack.Push("Hello")
	a := stack.Pop()
	require.True(t, stack.IsEmpty())
	require.PanicsWithValue(t, "The stack is empty", func() { stack.Pop() })
	require.EqualValues(t, "Hello", a)

	stack.Push("0")
	stack.Push("Hello")
	stack.Push("")
	require.EqualValues(t, "", stack.Peek())

	b := stack.Pop()
	require.EqualValues(t, "Hello", stack.Peek())
	require.EqualValues(t, "", b)

	stack.Pop()
	require.EqualValues(t, "0", stack.Peek())

	stack.Pop()
	require.True(t, stack.IsEmpty())

	require.PanicsWithValue(t, "The stack is empty", func() { stack.Pop() })
}

func TestPushAny(t *testing.T) {
	stack := ADTStack.CreateDynamicStack[any]()

	stack.Push(0)
	require.False(t, stack.IsEmpty())
	require.EqualValues(t, 0, stack.Peek())

	stack.Push("Hello")
	require.False(t, stack.IsEmpty())
	require.EqualValues(t, "Hello", stack.Peek())

	stack.Push(0)
	require.False(t, stack.IsEmpty())
	require.EqualValues(t, 0, stack.Peek())

	stack.Push("")
	require.False(t, stack.IsEmpty())
	require.EqualValues(t, "", stack.Peek())
}

func TestPopAny(t *testing.T) {
	stack := ADTStack.CreateDynamicStack[any]()

	require.PanicsWithValue(t, "The stack is empty", func() { stack.Pop() })

	stack.Push(0)
	a := stack.Pop()
	require.True(t, stack.IsEmpty())
	require.PanicsWithValue(t, "The stack is empty", func() { stack.Pop() })
	require.EqualValues(t, 0, a)

	stack.Push("Hello")
	stack.Push(0)
	stack.Push("")
	require.EqualValues(t, "", stack.Peek())

	b := stack.Pop()
	require.EqualValues(t, 0, stack.Peek())
	require.EqualValues(t, "", b)

	stack.Pop()
	require.EqualValues(t, "Hello", stack.Peek())

	stack.Pop()
	require.True(t, stack.IsEmpty())

	require.PanicsWithValue(t, "The stack is empty", func() { stack.Pop() })
}

func TestPushArray(t *testing.T) {
	stack := ADTStack.CreateDynamicStack[[2]int]()

	stack.Push([2]int{})
	require.False(t, stack.IsEmpty())
	require.EqualValues(t, [2]int{}, stack.Peek())

	stack.Push([2]int{1, 3})
	require.False(t, stack.IsEmpty())
	require.EqualValues(t, [2]int{1, 3}, stack.Peek())

	stack.Push([2]int{})
	require.False(t, stack.IsEmpty())
	require.EqualValues(t, [2]int{}, stack.Peek())

	stack.Push([2]int{42, 0})
	require.False(t, stack.IsEmpty())
	require.EqualValues(t, [2]int{42, 0}, stack.Peek())
}

func TestPopArray(t *testing.T) {
	stack := ADTStack.CreateDynamicStack[[2]int]()

	require.PanicsWithValue(t, "The stack is empty", func() { stack.Pop() })

	stack.Push([2]int{})
	a := stack.Pop()
	require.True(t, stack.IsEmpty())
	require.PanicsWithValue(t, "The stack is empty", func() { stack.Pop() })
	require.EqualValues(t, [2]int{}, a)

	stack.Push([2]int{1, 3})
	stack.Push([2]int{})
	stack.Push([2]int{42, 0})
	require.EqualValues(t, [2]int{42, 0}, stack.Peek())

	b := stack.Pop()
	require.EqualValues(t, [2]int{}, stack.Peek())
	require.EqualValues(t, [2]int{42, 0}, b)

	stack.Pop()
	require.EqualValues(t, [2]int{1, 3}, stack.Peek())

	stack.Pop()
	require.True(t, stack.IsEmpty())

	require.PanicsWithValue(t, "The stack is empty", func() { stack.Pop() })
}

func TestVolumeInt(t *testing.T) {
	stack := ADTStack.CreateDynamicStack[int]()

	for i := 0; i <= 10000; i++ {
		stack.Push(i)
		require.EqualValues(t, i, stack.Peek())
	}
	require.False(t, stack.IsEmpty())

	for i := 0; i <= 10000; i++ {
		require.EqualValues(t, 10000-i, stack.Peek())
		stack.Pop()
	}
	require.True(t, stack.IsEmpty())
	require.PanicsWithValue(t, "The stack is empty", func() { stack.Peek() })
}

func TestVolumeStr(t *testing.T) {
	stack := ADTStack.CreateDynamicStack[string]()

	for i := 0; i <= 10000; i++ {
		stack.Push(strconv.Itoa(i))
		require.EqualValues(t, strconv.Itoa(i), stack.Peek())
	}
	require.False(t, stack.IsEmpty())

	for i := 0; i <= 10000; i++ {
		require.EqualValues(t, strconv.Itoa(10000-i), stack.Peek())
		stack.Pop()
	}
	require.True(t, stack.IsEmpty())
	require.PanicsWithValue(t, "The stack is empty", func() { stack.Peek() })
}
