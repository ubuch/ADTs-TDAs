package dictionary

import "golang.org/x/exp/constraints"

// constraints.Ordered is used so keys can be compared using <, <=, >= and > operators
type OrderedDictionary[K constraints.Ordered, V comparable] interface {
	Dictionary[K, V]

	// RangeIterate iterates only over the elements whose keys are within the given range,
	// including the boundary keys if they exist.
	RangeIterate(from *K, to *K, visit func(key K, value V) bool)

	// RangeIterator creates a DictionaryIterator that iterates only over the keys within the given range.
	RangeIterator(from *K, to *K) DictionaryIterator[K, V]
}
