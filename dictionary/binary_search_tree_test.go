package dictionary_test

import (
	ADTDictionary "adts/dictionary"
	"fmt"
	"github.com/stretchr/testify/require"
	"testing"
)

var VOLUME_SIZES = []int{12500, 25000, 50000, 100000, 200000, 400000}

func TestEmptyDictionary(t *testing.T) {
	t.Log("Checks that an empty dictionary has no keys")
	dic := ADTDictionary.CreateBST[string, string]()
	require.EqualValues(t, 0, dic.Size())
	require.False(t, dic.Contains("A"))
	require.PanicsWithValue(t, "The key does not exist in the dictionary", func() { dic.Get("A") })
	require.PanicsWithValue(t, "The key does not exist in the dictionary", func() { dic.Delete("A") })
}

func TestDefaultKey(t *testing.T) {
	t.Log("Checks that default keys are not present in an empty dictionary")

	dic := ADTDictionary.CreateBST[string, string]()
	require.False(t, dic.Contains(""))
	require.PanicsWithValue(t, "The key does not exist in the dictionary", func() { dic.Get("") })
	require.PanicsWithValue(t, "The key does not exist in the dictionary", func() { dic.Delete("") })

	dicNum := ADTDictionary.CreateBST[int, string]()
	require.False(t, dicNum.Contains(0))
	require.PanicsWithValue(t, "The key does not exist in the dictionary", func() { dicNum.Get(0) })
	require.PanicsWithValue(t, "The key does not exist in the dictionary", func() { dicNum.Delete(0) })
}

func TestSingleElement(t *testing.T) {
	t.Log("Checks that a dictionary with one element behaves correctly")

	dic := ADTDictionary.CreateBST[string, int]()
	dic.Put("A", 10)

	require.EqualValues(t, 1, dic.Size())
	require.True(t, dic.Contains("A"))
	require.False(t, dic.Contains("B"))
	require.EqualValues(t, 10, dic.Get("A"))
	require.PanicsWithValue(t, "The key does not exist in the dictionary", func() { dic.Get("B") })
}

func TestPut(t *testing.T) {
	t.Log("Stores several elements and validates dictionary behavior")

	keys := []string{"Cat", "Dog", "Cow"}
	values := []string{"meow", "woof", "moo"}

	dic := ADTDictionary.CreateBST[string, string]()

	for i := 0; i < len(keys); i++ {
		require.False(t, dic.Contains(keys[i]))
		dic.Put(keys[i], values[i])
		require.True(t, dic.Contains(keys[i]))
		require.EqualValues(t, values[i], dic.Get(keys[i]))
		require.EqualValues(t, i+1, dic.Size())
	}
}

func TestValueReplacement(t *testing.T) {
	t.Log("Replaces existing values")

	dic := ADTDictionary.CreateBST[string, string]()
	dic.Put("Cat", "meow")
	dic.Put("Dog", "woof")

	dic.Put("Cat", "mew")
	dic.Put("Dog", "bark")

	require.EqualValues(t, 2, dic.Size())
	require.EqualValues(t, "mew", dic.Get("Cat"))
	require.EqualValues(t, "bark", dic.Get("Dog"))
}

func TestDelete(t *testing.T) {
	t.Log("Deletes elements and validates behavior")

	dic := ADTDictionary.CreateBST[string, string]()
	dic.Put("Cat", "meow")
	dic.Put("Dog", "woof")
	dic.Put("Cow", "moo")

	require.EqualValues(t, "moo", dic.Delete("Cow"))
	require.False(t, dic.Contains("Cow"))
	require.EqualValues(t, 2, dic.Size())

	require.EqualValues(t, "meow", dic.Delete("Cat"))
	require.False(t, dic.Contains("Cat"))
	require.EqualValues(t, 1, dic.Size())

	require.EqualValues(t, "woof", dic.Delete("Dog"))
	require.False(t, dic.Contains("Dog"))
	require.EqualValues(t, 0, dic.Size())
}

func TestNumericKeys(t *testing.T) {
	t.Log("Works with numeric keys")

	dic := ADTDictionary.CreateBST[int, string]()
	dic.Put(10, "ten")

	require.True(t, dic.Contains(10))
	require.EqualValues(t, "ten", dic.Get(10))
	require.EqualValues(t, "ten", dic.Delete(10))
	require.False(t, dic.Contains(10))
}

func TestNilValues(t *testing.T) {
	t.Log("Allows nil values")

	dic := ADTDictionary.CreateBST[string, *int]()
	dic.Put("Fish", nil)

	require.True(t, dic.Contains("Fish"))
	require.Nil(t, dic.Get("Fish"))
	require.Nil(t, dic.Delete("Fish"))
}

func TestInternalIteration(t *testing.T) {
	t.Log("Iterates all elements exactly once")

	dic := ADTDictionary.CreateBST[int, int]()
	for i := 0; i < 100; i++ {
		dic.Put(i, i)
	}

	count := 0
	dic.Iterate(func(k, v int) bool {
		require.EqualValues(t, k, v)
		count++
		return true
	})

	require.EqualValues(t, 100, count)
}

func TestIteratorEmpty(t *testing.T) {
	t.Log("Iterator over empty dictionary")

	dic := ADTDictionary.CreateBST[string, int]()
	it := dic.Iterator()

	require.False(t, it.HasNext())
	require.PanicsWithValue(t, "The iterator has finished iterating", func() { it.Current() })
	require.PanicsWithValue(t, "The iterator has finished iterating", func() { it.Next() })
}

func TestIteratorFullTraversal(t *testing.T) {
	t.Log("Iterates all elements in-order without range")

	dic := ADTDictionary.CreateBST[int, int]()
	values := []int{5, 2, 8, 1, 3, 7, 9}

	for _, v := range values {
		dic.Put(v, v)
	}

	it := dic.Iterator()

	expected := []int{1, 2, 3, 5, 7, 8, 9}
	i := 0

	for it.HasNext() {
		k, v := it.Current()
		require.EqualValues(t, expected[i], k)
		require.EqualValues(t, expected[i], v)
		it.Next()
		i++
	}

	require.EqualValues(t, len(expected), i)
}

func TestRangeIteratorClosedRange(t *testing.T) {
	t.Log("Iterates elements within a closed range")

	dic := ADTDictionary.CreateBST[int, int]()
	for i := 1; i <= 10; i++ {
		dic.Put(i, i)
	}

	from, to := 3, 7
	it := dic.RangeIterator(&from, &to)

	expected := []int{3, 4, 5, 6, 7}
	i := 0

	for it.HasNext() {
		k, v := it.Current()
		require.EqualValues(t, expected[i], k)
		require.EqualValues(t, expected[i], v)
		it.Next()
		i++
	}

	require.EqualValues(t, len(expected), i)
}

func TestRangeIteratorNoFrom(t *testing.T) {
	t.Log("Iterates from minimum key to 'to'")

	dic := ADTDictionary.CreateBST[int, int]()
	for i := 1; i <= 10; i++ {
		dic.Put(i, i)
	}

	to := 4
	it := dic.RangeIterator(nil, &to)

	expected := []int{1, 2, 3, 4}
	i := 0

	for it.HasNext() {
		k, _ := it.Current()
		require.EqualValues(t, expected[i], k)
		it.Next()
		i++
	}

	require.EqualValues(t, len(expected), i)
}

func TestRangeIteratorNoTo(t *testing.T) {
	t.Log("Iterates from 'from' to maximum key")

	dic := ADTDictionary.CreateBST[int, int]()
	for i := 1; i <= 10; i++ {
		dic.Put(i, i)
	}

	from := 6
	it := dic.RangeIterator(&from, nil)

	expected := []int{6, 7, 8, 9, 10}
	i := 0

	for it.HasNext() {
		k, _ := it.Current()
		require.EqualValues(t, expected[i], k)
		it.Next()
		i++
	}

	require.EqualValues(t, len(expected), i)
}

func TestRangeIteratorEmptyRange(t *testing.T) {
	t.Log("Iterator over an empty range")

	dic := ADTDictionary.CreateBST[int, int]()
	for i := 1; i <= 5; i++ {
		dic.Put(i, i)
	}

	from, to := 4, 2
	it := dic.RangeIterator(&from, &to)

	require.False(t, it.HasNext())
	require.PanicsWithValue(t, "The iterator has finished iterating", func() {
		it.Current()
	})
}

func TestRangeIteratorNoMatchingKeys(t *testing.T) {
	t.Log("Range with no matching keys")

	dic := ADTDictionary.CreateBST[int, int]()
	dic.Put(10, 10)
	dic.Put(20, 20)
	dic.Put(30, 30)

	from, to := 1, 5
	it := dic.RangeIterator(&from, &to)

	require.False(t, it.HasNext())
}

func runVolumeTest(b *testing.B, n int) {
	dic := ADTDictionary.CreateBST[string, int]()
	keys := make([]string, n)

	for i := 0; i < n; i++ {
		keys[i] = fmt.Sprintf("%08d", i)
		dic.Put(keys[i], i)
	}

	require.EqualValues(b, n, dic.Size())

	for i := 0; i < n; i++ {
		require.True(b, dic.Contains(keys[i]))
		require.EqualValues(b, i, dic.Get(keys[i]))
	}

	for i := 0; i < n; i++ {
		require.EqualValues(b, i, dic.Delete(keys[i]))
	}

	require.EqualValues(b, 0, dic.Size())
}

func BenchmarkBSTDictionary(b *testing.B) {
	for _, n := range VOLUME_SIZES {
		b.Run(fmt.Sprintf("%d elements", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				runVolumeTest(b, n)
			}
		})
	}
}
