package dictionary

type closedHashIterator[K, V comparable] struct {
	hash  *closedHash[K, V]
	index int
}

func (iterator *closedHashIterator[K, V]) HasNext() bool {
	return iterator.index != FINISHED
}

func (iterator *closedHashIterator[K, V]) Current() (K, V) {
	if !iterator.HasNext() {
		panic(ERROR_FINISHED_ITERATOR)
	}
	entry := iterator.hash.table[iterator.index]
	return entry.key, entry.value
}

func (iterator *closedHashIterator[K, V]) Next() {
	if !iterator.HasNext() {
		panic(ERROR_FINISHED_ITERATOR)
	}
	iterator.findNext()
}

func (iterator *closedHashIterator[K, V]) findNext() {
	for iterator.index++; iterator.index < iterator.hash.capacity; iterator.index++ {
		if iterator.hash.table[iterator.index].state == OCCUPIED {
			return
		}
	}
	iterator.index = FINISHED
}
