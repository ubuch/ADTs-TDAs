package dictionary

type Dictionary[K, V any] interface {

	// Put inserts the key-value pair into the dictionary. If the key already exists, its value is updated.
	Put(key K, value V)

	// Contains returns true if the key exists in the dictionary, or false otherwise.
	Contains(key K) bool

	// Get returns the value associated with the given key.
	// Panics if the key doesn't exist.
	Get(key K) V

	// Delete removes the given key from the dictionary, returning its associated value.
	// Panics if the key doesn't exist.
	Delete(key K) V

	// Size returns the number of elements in the dictionary
	Size() int

	// Iterate traverses the dictionary, applying the visit function to each element.
	Iterate(visit func(key K, value V) bool)

	// Iterator returns an iterator for this dictionary.
	Iterator() DictionaryIterator[K, V]
}

type DictionaryIterator[K, V any] interface {

	// HasNext returns true if the iterator has more elements.
	// That is, if there is an element at the iterator's current position.
	HasNext() bool

	// Current returns the key-value pair at the iterator's current position.
	// Panics if the iterator has no current element.
	Current() (K, V)

	// Next advances the iterator to the next element.
	// Panics if there is no next element.
	Next()
}
