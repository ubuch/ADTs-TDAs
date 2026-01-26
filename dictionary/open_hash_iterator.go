package dictionary

import ADTList "adts/list"

type openHashIterator[K, V comparable] struct {
	hash     *openHash[K, V]
	index    int
	listIter ADTList.ListIterator[pair[K, V]]
}

func (iterator *openHashIterator[K, V]) HasNext() bool {
	return iterator.listIter != nil && iterator.listIter.HasNext()
}

func (iterator *openHashIterator[K, V]) Current() (K, V) {
	if iterator.listIter == nil {
		panic(ERROR_FINISHED_ITERATOR)
	}
	pair := iterator.listIter.PeekCurrent()
	return pair.key, pair.value
}

func (iterator *openHashIterator[K, V]) Next() {
	if iterator.listIter == nil {
		panic(ERROR_FINISHED_ITERATOR)
	}
	iterator.listIter.Next()
	if !iterator.listIter.HasNext() {
		iterator.findNext()
	}
}

func (iterator *openHashIterator[K, V]) findNext() {
	for iterator.index < iterator.hash.capacity {
		iter := iterator.hash.table[iterator.index].Iterator()
		iterator.index++
		if iter.HasNext() {
			iterator.listIter = iter
			return
		}
	}
	iterator.listIter = nil
}
