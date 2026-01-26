package list_test

import (
	ADTList "adts/list"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	volume           int = 10000
	repetitions_5    int = 5
	ERROR_ITERATOR       = ADTList.ERROR_ITERATOR
	ERROR_EMPTY_LIST     = ADTList.ERROR_EMPTY_LIST
)

type structTest struct {
	str  string
	ints int
}
type test struct {
	name string
	fn   func(*testing.T)
}

type optsIterateGeneral[T any] struct {
	function func(acc *T, val T)
	expected T
}
type optsIterateBreak[T any] struct {
	optsIterateGeneral[T]
	breakC T
	times  int
}

// newSequentialValueGenerator returns a function that generates sequential values of type T.
// Supported types are int, float64, string and structTest{str string; ints int}
// e.g.
// 1)
//
//	intGen := newSequentialValueGenerator[int]()
//	fmt.Println(intGen()) // 0
//	fmt.Println(intGen()) // 1
//	fmt.Println(intGen()) // 2
//
// 2)
//
//	strGen := newSequentialValueGenerator[string]()
//	fmt.Println(strGen()) // ""
//	fmt.Println(strGen()) // "a"
//	fmt.Println(strGen()) // "b"
//	...
//	fmt.Println(strGen()) // "aa"
//	fmt.Println(strGen()) // "ab"
func newSequentialValueGenerator[T any]() func() T {
	switch any(*new(T)).(type) {
	case int:
		var i int
		return func() T {
			val := i
			i++
			return any(val).(T)
		}
	case float64:
		var i float64
		return func() T {
			val := i
			i += 0.001
			return any(val).(T)
		}
	case string:
		possibleChars := "abcdefghijklmnopqrstuvwxyz0123456789"
		var i int
		return func() T {
			n := i
			i++
			s := ""
			for n >= 0 {
				r := n % len(possibleChars)
				s = string(possibleChars[r]) + s
				n = n/len(possibleChars) - 1
			}
			return any(s).(T)
		}
	case structTest:
		strGen := newSequentialValueGenerator[string]()
		intGen := newSequentialValueGenerator[int]()
		return func() T {
			retVal := structTest{
				str: strGen(), ints: intGen(),
			}
			return any(retVal).(T)
		}
	default:
		panic("unsopported type")
	}
}

func joinFrontBackSlices[T comparable](front, back []T) []T {
	expected := make([]T, 0, len(front)+len(back))
	for j := len(front) - 1; j >= 0; j-- {
		// last in array is last to be pushed front, so first in the list
		expected = append(expected, front[j])
	}
	expected = append(expected, back...)
	// back array preserves order (first pushed back, is the first in the array and in the list)
	return expected
}

/* ---------------------------- TESTS ---------------------------- */

// testNewListIsEmpty asserts the newly created List is empty
func testNewListIsEmpty[T comparable](t *testing.T) {
	l := ADTList.CreateLinkedList[T]()
	require.True(t, l.IsEmpty())
}

// testRemoveHeadNewList asserts the newly created list is empty and that it panics when trying to remove the head
func testRemoveHeadNewList[T comparable](t *testing.T) {
	l := ADTList.CreateLinkedList[T]()
	require.True(t, l.IsEmpty() && l.Length() == 0)
	require.PanicsWithValue(t, ERROR_EMPTY_LIST, func() { l.DeleteFirst() })
}

// testPeekFrontNewList asserts the newly created List is empty and that it panics when trying to front-peek
func testPeekFrontNewList[T comparable](t *testing.T) {
	l := ADTList.CreateLinkedList[T]()
	require.True(t, l.IsEmpty() && l.Length() == 0)
	require.PanicsWithValue(t, ERROR_EMPTY_LIST, func() { l.PeekFirst() })
}

// testPeekBackNewList asserts the newly created List is empty and that it panics when trying to back-peek
func testPeekBackNewList[T comparable](t *testing.T) {
	l := ADTList.CreateLinkedList[T]()
	require.True(t, l.IsEmpty() && l.Length() == 0)
	require.PanicsWithValue(t, ERROR_EMPTY_LIST, func() { l.PeekLast() })
}

func testIsEmptyAfterPushFront[T comparable](t *testing.T) {
	l := ADTList.CreateLinkedList[T]()
	valGen := newSequentialValueGenerator[T]()
	require.True(t, l.IsEmpty() && l.Length() == 0)
	l.InsertFirst(valGen())
	require.False(t, l.IsEmpty() && l.Length() == 1)
}

func testIsEmptyAfterPushBack[T comparable](t *testing.T) {
	l := ADTList.CreateLinkedList[T]()
	valGen := newSequentialValueGenerator[T]()
	require.True(t, l.IsEmpty() && l.Length() == 0)
	l.InsertLast(valGen())
	require.False(t, l.IsEmpty() && l.Length() == 1)
}

func testIsEmptyAfterPopFront[T comparable](t *testing.T) {
	l := ADTList.CreateLinkedList[T]()
	valGen := newSequentialValueGenerator[T]()
	require.True(t, l.IsEmpty())
	val := valGen()
	l.InsertFirst(val)
	require.False(t, l.IsEmpty() && l.Length() == 1)
	require.True(t, val == l.PeekFirst() && val == l.DeleteFirst() && l.IsEmpty())
	require.PanicsWithValue(t, ERROR_EMPTY_LIST, func() { l.DeleteFirst() })
	require.PanicsWithValue(t, ERROR_EMPTY_LIST, func() { l.PeekFirst() })
	require.PanicsWithValue(t, ERROR_EMPTY_LIST, func() { l.PeekLast() })
}

func testPushAndPeek[T comparable](t *testing.T) {
	l := ADTList.CreateLinkedList[T]()
	valGen := newSequentialValueGenerator[T]()
	require.True(t, l.IsEmpty())
	val := valGen()
	l.InsertFirst(val)
	require.False(t, l.IsEmpty())
	require.True(t, val == l.PeekFirst() && val == l.PeekLast())
	val2 := valGen()
	l.InsertFirst(val2)
	require.True(t, val2 == l.PeekFirst() && val == l.PeekLast() && l.Length() == 2)
	require.True(t, val2 == l.DeleteFirst() && val == l.DeleteFirst())
	require.PanicsWithValue(t, ERROR_EMPTY_LIST, func() { l.DeleteFirst() })
	require.PanicsWithValue(t, ERROR_EMPTY_LIST, func() { l.PeekFirst() })
	require.PanicsWithValue(t, ERROR_EMPTY_LIST, func() { l.PeekLast() })
}

func runIterateSumAllTest[T comparable](t *testing.T, opts optsIterateGeneral[T]) {
	l := ADTList.CreateLinkedList[T]()
	gen := newSequentialValueGenerator[T]()

	for range repetitions_5 {
		l.InsertLast(gen())
	}

	var acc T
	l.Iterate(func(x T) bool {
		opts.function(&acc, x)
		return true
	})

	require.True(t, opts.expected == acc)
}

func testIterateSum[T comparable](t *testing.T) {
	switch any(*new(T)).(type) {
	case int:
		runIterateSumAllTest(t,
			optsIterateGeneral[int]{
				function: func(acc *int, val int) { *acc += val },
				expected: 0 + 1 + 2 + 3 + 4,
			},
		)
	case float64:
		runIterateSumAllTest(t,
			optsIterateGeneral[float64]{
				function: func(acc *float64, val float64) { *acc += val },
				expected: 0.0 + 0.001 + 0.002 + 0.003 + 0.004,
			},
		)
	case string:
		runIterateSumAllTest(t,
			optsIterateGeneral[string]{
				function: func(acc *string, val string) { *acc += val },
				expected: "a" + "b" + "c" + "d" + "e",
			},
		)
	case structTest:
		runIterateSumAllTest(t,
			optsIterateGeneral[structTest]{
				function: func(acc *structTest, val structTest) {
					acc.ints += val.ints
					acc.str += val.str
				},
				expected: structTest{ints: 0 + 1 + 2 + 3 + 4, str: "a" + "b" + "c" + "d" + "e"},
			},
		)
	default:
		t.Fatalf("unsupported type in TestIterateSum")
	}
}

func runIterateBreak[T comparable](t *testing.T, opts optsIterateBreak[T]) {
	l := ADTList.CreateLinkedList[T]()
	gen := newSequentialValueGenerator[T]()

	for range volume {
		l.InsertLast(gen())
	}

	var repetitions int
	var acc T
	var breakingC T
	l.Iterate(func(x T) bool {
		if x == opts.breakC {
			breakingC = x
			return false
		}
		opts.function(&acc, x)
		repetitions++
		return true
	})

	require.True(t, opts.expected == acc)
	require.True(t, repetitions == opts.times)
	require.True(t, breakingC == opts.breakC)
}

func testIterateBreak[T comparable](t *testing.T) {
	switch any(*new(T)).(type) {
	case int:
		runIterateBreak(t,
			optsIterateBreak[int]{
				optsIterateGeneral: optsIterateGeneral[int]{
					function: func(acc *int, val int) { *acc += val },
					expected: 0 + 1 + 2 + 3 + 4 + 5 + 6 + 7 + 8,
				},
				breakC: 9,
				times:  9,
			},
		)
	case float64:
		runIterateBreak(t,
			optsIterateBreak[float64]{
				optsIterateGeneral: optsIterateGeneral[float64]{
					function: func(acc *float64, val float64) { *acc += val },
					expected: 0.0 + 0.001 + 0.002 + 0.003 + 0.004,
				},
				breakC: 0.005,
				times:  5,
			},
		)
	case string:
		runIterateBreak(t,
			optsIterateBreak[string]{
				optsIterateGeneral: optsIterateGeneral[string]{
					function: func(acc *string, val string) { *acc += val },
					expected: "a" + "b" + "c" + "d" + "e" + "f",
				},
				breakC: "g",
				times:  6,
			},
		)
	case structTest:
		t.Logf("StructTest is not used as type for testIterateBreak")
	default:
		t.Fatalf("unsupported type in TestIterateSum")
	}
}

func testListVolumePushFront[T comparable](t *testing.T) {
	l := ADTList.CreateLinkedList[T]()
	valGen := newSequentialValueGenerator[T]()
	require.True(t, l.IsEmpty() && l.Length() == 0)
	valuesPushedFront := make([]T, 0, volume)
	for range volume {
		require.True(t, l.Length() == len(valuesPushedFront))
		val := valGen()
		valuesPushedFront = append(valuesPushedFront, val)
		l.InsertFirst(val)
	}
	for i := range volume - 1 {
		require.True(t, l.Length() == len(valuesPushedFront)-i)
		require.True(t, l.PeekLast() == valuesPushedFront[0])
		require.True(t, l.PeekFirst() == valuesPushedFront[len(valuesPushedFront)-1-i])
		require.True(t, l.DeleteFirst() == valuesPushedFront[len(valuesPushedFront)-1-i])
	}

	require.True(t, l.Length() == 1 && l.DeleteFirst() == valuesPushedFront[0])
	require.PanicsWithValue(t, ERROR_EMPTY_LIST, func() { l.DeleteFirst() })
	require.PanicsWithValue(t, ERROR_EMPTY_LIST, func() { l.PeekFirst() })
	require.PanicsWithValue(t, ERROR_EMPTY_LIST, func() { l.PeekLast() })
}

func testListVolumePushBack[T comparable](t *testing.T) {
	l := ADTList.CreateLinkedList[T]()
	valGen := newSequentialValueGenerator[T]()
	require.True(t, l.IsEmpty() && l.Length() == 0)
	valuesPushedBack := make([]T, 0, volume)
	for range volume {
		require.True(t, l.Length() == len(valuesPushedBack))
		val := valGen()
		valuesPushedBack = append(valuesPushedBack, val)
		l.InsertLast(val)
	}
	for i := range volume - 1 {
		require.True(t, l.Length() == len(valuesPushedBack)-i)
		require.True(t, l.PeekLast() == valuesPushedBack[len(valuesPushedBack)-1])
		require.True(t, l.PeekFirst() == valuesPushedBack[0+i])
		require.True(t, l.DeleteFirst() == valuesPushedBack[0+i])
	}

	require.True(t, l.Length() == 1 && l.DeleteFirst() == valuesPushedBack[len(valuesPushedBack)-1])
	require.PanicsWithValue(t, ERROR_EMPTY_LIST, func() { l.DeleteFirst() })
	require.PanicsWithValue(t, ERROR_EMPTY_LIST, func() { l.PeekFirst() })
	require.PanicsWithValue(t, ERROR_EMPTY_LIST, func() { l.PeekLast() })
}

func testListVolumeInterleavedPushes[T comparable](t *testing.T) {
	l := ADTList.CreateLinkedList[T]()
	valGen := newSequentialValueGenerator[T]()

	require.True(t, l.IsEmpty() && l.Length() == 0)

	front := make([]T, 0, volume/2)
	back := make([]T, 0, volume/2)

	for i := range volume {
		val := valGen()

		if i%2 == 0 {
			l.InsertLast(val)
			back = append(back, val)
			require.True(t, val == l.PeekLast())
		} else {
			l.InsertFirst(val)
			front = append(front, val)
			require.True(t, val == l.PeekFirst())
		}

		require.True(t, len(front)+len(back) == l.Length())
		require.False(t, l.IsEmpty())
	}
	expected := joinFrontBackSlices(front, back)

	for i := range volume {
		require.True(t, expected[i] == l.PeekFirst())
		require.True(t, len(expected)-i == l.Length())
		require.True(t, expected[i] == l.DeleteFirst())
	}

	require.True(t, l.IsEmpty())
	require.PanicsWithValue(t, ERROR_EMPTY_LIST, func() { l.DeleteFirst() })
	require.PanicsWithValue(t, ERROR_EMPTY_LIST, func() { l.PeekFirst() })
	require.PanicsWithValue(t, ERROR_EMPTY_LIST, func() { l.PeekLast() })
}

func testIteratorOnEmptyList[T comparable](t *testing.T) {
	l := ADTList.CreateLinkedList[T]()
	iter := l.Iterator()
	require.PanicsWithValue(t, ERROR_ITERATOR, func() { iter.PeekCurrent() })
	require.PanicsWithValue(t, ERROR_ITERATOR, func() { iter.Next() })
	require.PanicsWithValue(t, ERROR_ITERATOR, func() { iter.Delete() })
}

func testIteratorInsertAndRemoveSingleElement[T comparable](t *testing.T) {
	l := ADTList.CreateLinkedList[T]()
	iter := l.Iterator()
	valGen := newSequentialValueGenerator[T]()
	val := valGen()
	iter.Insert(val)
	require.False(t, l.IsEmpty())
	require.True(t, l.Length() == 1)
	require.True(t, val == iter.PeekCurrent())

	require.True(t, val == iter.Delete())
	require.True(t, l.IsEmpty() && !iter.HasNext())
	require.PanicsWithValue(t, ERROR_ITERATOR, func() { iter.PeekCurrent() })
	require.PanicsWithValue(t, ERROR_ITERATOR, func() { iter.Next() })
	require.PanicsWithValue(t, ERROR_ITERATOR, func() { iter.Delete() })
}

func testIteratorInsertAndRemoveSeveralElements[T comparable](t *testing.T) {
	l := ADTList.CreateLinkedList[T]()
	iter := l.Iterator()
	valGen := newSequentialValueGenerator[T]()
	val1 := valGen()
	val2 := valGen()
	val3 := valGen()
	iter.Insert(val1)
	iter.Insert(val2)
	iter.Insert(val3)
	require.False(t, l.IsEmpty())
	require.True(t, l.Length() == 3)
	require.True(t, val3 == iter.PeekCurrent())
	require.True(t, val3 == iter.Delete())
	require.False(t, l.IsEmpty() && !iter.HasNext())

	require.True(t, l.Length() == 2)
	require.True(t, val2 == iter.PeekCurrent())
	require.True(t, val2 == iter.Delete())

	require.True(t, l.Length() == 1)
	require.True(t, val1 == iter.PeekCurrent())
	require.True(t, val1 == iter.Delete())

	require.PanicsWithValue(t, ERROR_ITERATOR, func() { iter.PeekCurrent() })
	require.PanicsWithValue(t, ERROR_ITERATOR, func() { iter.Next() })
	require.PanicsWithValue(t, ERROR_ITERATOR, func() { iter.Delete() })
}
func testIteratorInsertMultipleAndTraverse[T comparable](t *testing.T) {
	l := ADTList.CreateLinkedList[T]()
	iter := l.Iterator()
	valGen := newSequentialValueGenerator[T]()

	valuesInserted := make([]T, 0, repetitions_5)
	for range repetitions_5 {
		val := valGen()
		valuesInserted = append(valuesInserted, val)
		iter.Insert(val) // == insert at head
		require.True(t, val == iter.PeekCurrent())
	}

	require.True(t, l.Length() == repetitions_5)
	require.True(t, iter.HasNext())

	// last appended is the first of list
	for i := range repetitions_5 {
		require.True(t, valuesInserted[len(valuesInserted)-1-i] == iter.PeekCurrent())
		iter.Next()
	}
	require.False(t, iter.HasNext())
	require.PanicsWithValue(t, ERROR_ITERATOR, func() { iter.PeekCurrent() })
	require.PanicsWithValue(t, ERROR_ITERATOR, func() { iter.Next() })
	require.PanicsWithValue(t, ERROR_ITERATOR, func() { iter.Delete() })
}

func testIteratorRemoveFromHeadAndMiddle[T comparable](t *testing.T) {
	l := ADTList.CreateLinkedList[T]()
	iter := l.Iterator()
	valGen := newSequentialValueGenerator[T]()

	valuesInserted := make([]T, 0, 3)

	for range 3 {
		val := valGen()
		valuesInserted = append(valuesInserted, val)
		iter.Insert(val)
	}
	require.True(t, l.Length() == 3)

	z, y, x := valuesInserted[0], valuesInserted[1], valuesInserted[2]
	// list: ['x', y, z] -> ['y', z]
	require.True(t, iter.Delete() == x)
	require.True(t, l.Length() == 2 && iter.PeekCurrent() == y)

	// list: ['y', z] -> [y, 'z'] -> [y]
	iter.Next()
	require.True(t, iter.Delete() == z && l.Length() == 1)

	require.False(t, iter.HasNext())
	require.PanicsWithValue(t, ERROR_ITERATOR, func() { iter.PeekCurrent() })
	require.PanicsWithValue(t, ERROR_ITERATOR, func() { iter.Next() })
	require.PanicsWithValue(t, ERROR_ITERATOR, func() { iter.Delete() })
}

// runGenericListTests runs unit tests to verify correct list behaviour with the provided type parameter / generic
// Done in a table-driven form
func runGenericListTests[T comparable](t *testing.T, suffixType string) {
	// https://pkg.go.dev/testing#T.Run
	// https://go.dev/wiki/TableDrivenTests
	// https://dev.to/boncheff/table-driven-unit-tests-in-go-407b
	tests := []test{
		{name: "/NewListIsEmpty", fn: testNewListIsEmpty[T]},
		{name: "/RemoveHeadNewList", fn: testRemoveHeadNewList[T]},
		{name: "/FrontPeekNewList", fn: testPeekFrontNewList[T]},
		{name: "/BackPeekNewList", fn: testPeekBackNewList[T]},
		{name: "/IsEmptyAfterPushFront", fn: testIsEmptyAfterPushFront[T]},
		{name: "/IsEmptyAfterPushBack", fn: testIsEmptyAfterPushBack[T]},
		{name: "/IsEmptyAfterPopFront", fn: testIsEmptyAfterPopFront[T]},
		{name: "/PushAndPeek", fn: testPushAndPeek[T]},
		{name: "/ListVolumePushFront", fn: testListVolumePushFront[T]},
		{name: "/ListVolumePushBack", fn: testListVolumePushBack[T]},
		{name: "/ListVolumeInterleavedPushes", fn: testListVolumeInterleavedPushes[T]},
		// Internal Iterator TESTS:
		{name: "/IterateSum", fn: testIterateSum[T]},
		{name: "/IterateBreak", fn: testIterateBreak[T]},
		// ITERATOR TESTS:
		{name: "/IteratorOnEmptyList", fn: testIteratorOnEmptyList[T]},
		{name: "/IteratorInsertAndRemoveSingleElement", fn: testIteratorInsertAndRemoveSingleElement[T]},
		{name: "/IteratorInsertAndRemoveSeveralElements", fn: testIteratorInsertAndRemoveSeveralElements[T]},
		{name: "/IteratorInsertMultipleAndTraverse", fn: testIteratorInsertMultipleAndTraverse[T]},
		{name: "/IteratorRemoveFromHeadAndMiddle", fn: testIteratorRemoveFromHeadAndMiddle[T]},
	}
	for _, testStruct := range tests {
		t.Run(suffixType+testStruct.name, func(t *testing.T) { testStruct.fn(t) })
	}
}

// TestGenericQueue runs unit tests for ADT list with 4 different data types: int, string, float64, and struct
func TestGenericQueue(t *testing.T) {
	runGenericListTests[int](t, "int")
	runGenericListTests[string](t, "string")
	runGenericListTests[float64](t, "float64")
	runGenericListTests[structTest](t, "structTest")
}
