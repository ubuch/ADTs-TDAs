package priority_queue_test

import (
	"math/rand/v2"
	"slices"
	"testing"

	ADTHeap "adts/priority_queue"

	"github.com/stretchr/testify/require"
)

func cmpInt(a, b int) int {
	return a - b
}

func cmpStr(a, b string) int {
	if a == b {
		return 0
	} else if a > b {
		return 1
	}
	return -1
}

func TestEmptyHeap(t *testing.T) {
	heap := ADTHeap.CreateHeap(cmpInt)

	require.True(t, heap.IsEmpty())
	require.Equal(t, 0, heap.Size())

	require.PanicsWithValue(t, "The queue is empty", func() { heap.Peek() })
	require.PanicsWithValue(t, "The queue is empty", func() { heap.Dequeue() })
}

func TestHeapEnqueueAndPeekInt(t *testing.T) {
	heap := ADTHeap.CreateHeap(cmpInt)

	heap.Enqueue(10)
	require.False(t, heap.IsEmpty())
	require.Equal(t, 1, heap.Size())
	require.Equal(t, 10, heap.Peek())

	heap.Enqueue(5)
	require.Equal(t, 2, heap.Size())
	require.Equal(t, 10, heap.Peek())

	heap.Enqueue(20)
	require.Equal(t, 3, heap.Size())
	require.Equal(t, 20, heap.Peek())
}
func TestHeapEnqueueAndPeekString(t *testing.T) {
	heap := ADTHeap.CreateHeap(cmpStr)

	heap.Enqueue("Canis lupus familiaris")
	require.False(t, heap.IsEmpty())
	require.Equal(t, 1, heap.Size())
	require.Equal(t, "Canis lupus familiaris", heap.Peek())

	heap.Enqueue("Avocado")
	require.Equal(t, 2, heap.Size())
	require.Equal(t, "Canis lupus familiaris", heap.Peek())

	heap.Enqueue("Xiaosaurus")
	require.Equal(t, 3, heap.Size())
	require.Equal(t, "Xiaosaurus", heap.Peek())
}
func TestHeapDequeueString(t *testing.T) {
	heap := ADTHeap.CreateHeap(cmpStr)

	heap.Enqueue("Canis lupus familiaris")
	heap.Enqueue("Avocado")
	heap.Enqueue("Xiaosaurus")
	require.Equal(t, 3, heap.Size())

	require.Equal(t, "Xiaosaurus", heap.Peek())
	require.Equal(t, "Xiaosaurus", heap.Dequeue())
	require.Equal(t, 2, heap.Size())

	require.Equal(t, "Canis lupus familiaris", heap.Peek())
	require.Equal(t, "Canis lupus familiaris", heap.Dequeue())
	require.Equal(t, 1, heap.Size())

	require.Equal(t, "Avocado", heap.Peek())
	require.Equal(t, "Avocado", heap.Dequeue())
	require.Equal(t, 0, heap.Size())

	require.True(t, heap.IsEmpty())
	require.PanicsWithValue(t, "The queue is empty", func() { heap.Peek() })
	require.PanicsWithValue(t, "The queue is empty", func() { heap.Dequeue() })
}
func TestHeapDequeueInt(t *testing.T) {
	heap := ADTHeap.CreateHeap(cmpInt)

	values := []int{5, 10, 3, 8, 1}
	for _, v := range values {
		heap.Enqueue(v)
	}
	require.Equal(t, 5, heap.Size())

	expected := []int{10, 8, 5, 3, 1}
	for _, v := range expected {
		require.Equal(t, v, heap.Peek())
		require.Equal(t, v, heap.Dequeue())
	}

	require.True(t, heap.IsEmpty())
	require.Equal(t, 0, heap.Size())
	require.PanicsWithValue(t, "The queue is empty", func() { heap.Peek() })
	require.PanicsWithValue(t, "The queue is empty", func() { heap.Dequeue() })
}
func TestHeapVolumeInt(t *testing.T) {
	heap := ADTHeap.CreateHeap(cmpInt)
	for i := 0; i < 10000; i++ {
		require.Equal(t, i, heap.Size())
		heap.Enqueue(i)
	}
	require.Equal(t, 10000, heap.Size())

	for i := 9999; i >= 0; i-- {
		require.Equal(t, i, heap.Peek())
		require.Equal(t, i, heap.Dequeue())
	}

	require.True(t, heap.IsEmpty())
	require.Equal(t, 0, heap.Size())
	require.PanicsWithValue(t, "The queue is empty", func() { heap.Peek() })
	require.PanicsWithValue(t, "The queue is empty", func() { heap.Dequeue() })
}
func TestHeapVolumeString(t *testing.T) {
	sorted := []string{"Alectinib", "Avocado", "Bacillus", "Bos taurus", "Canis lupus familiaris", "Cupressus macrocarpa", "Elephantidae", "Felis catus", "Lavandula angustifolia", "Lavender", "Methicillin-resistant Staphylococcus aureus", "Persea americana", "Pino-Limon", "Staphylococcus aureus", "Umeclidinio", "Velociraptor", "Volkswagen", "Xiaosaurus"}
	temp := make([]string, len(sorted))
	copy(temp, sorted)

	for range 10000 {
		rand.Shuffle(len(temp), func(i, j int) {
			temp[i], temp[j] = temp[j], temp[i]
		})
		heap := ADTHeap.CreateHeap(cmpStr)
		for _, v := range temp {
			heap.Enqueue(v)
		}
		require.Equal(t, "Xiaosaurus", heap.Peek())
		for i := len(sorted) - 1; i >= 0; i-- {
			require.Equal(t, sorted[i], heap.Dequeue())
		}
		require.True(t, heap.IsEmpty())
		require.Equal(t, 0, heap.Size())
		require.PanicsWithValue(t, "The queue is empty", func() { heap.Peek() })
		require.PanicsWithValue(t, "The queue is empty", func() { heap.Dequeue() })
	}
}
func TestHeapFromEmptyArray(t *testing.T) {
	heap := ADTHeap.CreateHeapFromSlice([]string{}, cmpStr)
	require.True(t, heap.IsEmpty())
	require.Equal(t, 0, heap.Size())
	require.PanicsWithValue(t, "The queue is empty", func() { heap.Peek() })
	require.PanicsWithValue(t, "The queue is empty", func() { heap.Dequeue() })

	heap.Enqueue("German Sheperd Black-solid")
	require.False(t, heap.IsEmpty())
	require.Equal(t, 1, heap.Size())
	require.Equal(t, "German Sheperd Black-solid", heap.Peek())

	heap.Enqueue("Belgian Sheperd Malinois")
	require.Equal(t, 2, heap.Size())
	require.Equal(t, "German Sheperd Black-solid", heap.Peek())

	heap.Enqueue("White Swiss Shepherd")
	require.Equal(t, 3, heap.Size())
	require.Equal(t, "White Swiss Shepherd", heap.Peek())

	require.Equal(t, "White Swiss Shepherd", heap.Dequeue())
	require.Equal(t, 2, heap.Size())
	require.Equal(t, "German Sheperd Black-solid", heap.Dequeue())
	require.Equal(t, 1, heap.Size())
	require.Equal(t, "Belgian Sheperd Malinois", heap.Dequeue())

	require.True(t, heap.IsEmpty())
	require.Equal(t, 0, heap.Size())
	require.PanicsWithValue(t, "The queue is empty", func() { heap.Peek() })
	require.PanicsWithValue(t, "The queue is empty", func() { heap.Dequeue() })
}

func TestHeapFromSliceVolumeInt(t *testing.T) {
	slice := []int{}
	for i := 0; i < 10000; i++ {
		slice = append(slice, i)
	}
	slice = append(slice, -1100)
	heap := ADTHeap.CreateHeapFromSlice(slice, cmpInt)
	require.Equal(t, 10001, heap.Size())

	for i := 9999; i >= 0; i-- {
		require.Equal(t, i, heap.Peek())
		require.Equal(t, i, heap.Dequeue())
	}
	require.Equal(t, 1, heap.Size())
	require.Equal(t, -1100, heap.Peek())
	require.Equal(t, -1100, heap.Dequeue())

	require.True(t, heap.IsEmpty())
	require.Equal(t, 0, heap.Size())
	require.PanicsWithValue(t, "The queue is empty", func() { heap.Peek() })
	require.PanicsWithValue(t, "The queue is empty", func() { heap.Dequeue() })
}
func TestHeapFromSliceVolumeString(t *testing.T) {
	sorted := []string{"Alectinib", "Avocado", "Bacillus", "Bos taurus", "Canis lupus familiaris", "Cupressus macrocarpa", "Elephantidae", "Felis catus", "Lavandula angustifolia", "Lavender", "Methicillin-resistant Staphylococcus aureus", "Persea americana", "Pino-Limon", "Staphylococcus aureus", "Umeclidinio", "Velociraptor", "Volkswagen", "Xiaosaurus"}
	temp := make([]string, len(sorted))
	copy(temp, sorted)

	for range 10000 {
		rand.Shuffle(len(temp), func(i, j int) {
			temp[i], temp[j] = temp[j], temp[i]
		})
		heap := ADTHeap.CreateHeapFromSlice(temp, cmpStr)
		require.Equal(t, "Xiaosaurus", heap.Peek())
		for i := len(sorted) - 1; i >= 0; i-- {
			require.Equal(t, sorted[i], heap.Dequeue())
		}
		require.True(t, heap.IsEmpty())
		require.Equal(t, 0, heap.Size())
		require.PanicsWithValue(t, "The queue is empty", func() { heap.Peek() })
		require.PanicsWithValue(t, "The queue is empty", func() { heap.Dequeue() })
	}
}

func TestHeapSortRandomInt(t *testing.T) {
	temp := []int{}
	sortedArr := []int{}
	for range 10000 {
		n := rand.IntN(10000)
		temp = append(temp, n)
		sortedArr = append(sortedArr, n)
	}
	slices.Sort(sortedArr)
	for range 100 {
		rand.Shuffle(len(temp), func(i, j int) {
			temp[i], temp[j] = temp[j], temp[i]
		})
		ADTHeap.HeapSort(temp, cmpInt)
		require.Equal(t, sortedArr, temp)
	}
}
func TestHeapSortStringVolume(t *testing.T) {
	sorted := []string{"Alectinib", "Avocado", "Bacillus", "Bos taurus", "Canis lupus familiaris", "Cupressus macrocarpa", "Elephantidae", "Felis catus", "Lavandula angustifolia", "Lavender", "Methicillin-resistant Staphylococcus aureus", "Persea americana", "Pino-Limon", "Staphylococcus aureus", "Umeclidinio", "Velociraptor", "Volkswagen", "Xiaosaurus"}
	temp := make([]string, len(sorted))
	copy(temp, sorted)

	for range 10000 {
		rand.Shuffle(len(temp), func(i, j int) {
			temp[i], temp[j] = temp[j], temp[i]
		})
		ADTHeap.HeapSort(temp, cmpStr)
		require.Equal(t, sorted, temp)
	}
}
