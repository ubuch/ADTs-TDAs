package dictionary

import ADTList "adts/list"

type pair[K, V comparable] struct {
	key   K
	value V
}

type openHash[K, V comparable] struct {
	table    []ADTList.List[pair[K, V]]
	capacity int
	occupied int
}

func CreateOpenHash[K, V comparable]() Dictionary[K, V] {
	hash := new(openHash[K, V])
	hash.table = make([]ADTList.List[pair[K, V]], INITIAL_CAPACITY)
	hash.capacity = INITIAL_CAPACITY
	hash.initializeTable()
	return hash
}

func (hash *openHash[K, V]) Put(key K, value V) {
	if float64(hash.occupied)/float64(hash.capacity) > MAX_LOAD_FACTOR {
		hash.resize(hash.capacity * CAPACITY_MULTIPLIER)
	}
	iter, found := hash.findPair(key)
	if found {
		iter.Delete()
	} else {
		hash.occupied++
	}
	iter.Insert(pair[K, V]{key, value})
}

func (hash *openHash[K, V]) Contains(key K) bool {
	_, found := hash.findPair(key)
	return found
}

func (hash *openHash[K, V]) Get(key K) V {
	iter, found := hash.findPair(key)
	if !found {
		panic(KEY_ERROR)
	}
	return iter.PeekCurrent().value
}

func (hash *openHash[K, V]) Delete(key K) V {
	iter, found := hash.findPair(key)
	if !found {
		panic(KEY_ERROR)
	}
	hash.occupied--
	return iter.Delete().value
}

func (hash *openHash[K, V]) Size() int {
	return hash.occupied
}

func (hash *openHash[K, V]) Iterate(visit func(K, V) bool) {
	shouldContinue := true
	for _, list := range hash.table {
		list.Iterate(func(pair pair[K, V]) bool {
			if !visit(pair.key, pair.value) {
				shouldContinue = false
				return false
			}
			return true
		})
		if !shouldContinue {
			return
		}
	}
}

func (hash *openHash[K, V]) Iterator() DictionaryIterator[K, V] {
	iterator := new(openHashIterator[K, V])
	iterator.hash = hash
	iterator.findNext()
	return iterator
}

// Initializes all buckets of the hash table as empty lists.
func (hash *openHash[K, V]) initializeTable() {
	for i := 0; i < hash.capacity; i++ {
		hash.table[i] = ADTList.CreateLinkedList[pair[K, V]]()
	}
}

// findPair returns a list iterator positioned at the key-value pair associated
// with the given key, and a boolean indicating wether it exists or not.
func (hash *openHash[K, V]) findPair(key K) (ADTList.ListIterator[pair[K, V]], bool) {
	index := hashIndex(key, hash.capacity)
	listIter := hash.table[index].Iterator()
	for listIter.HasNext() {
		if listIter.PeekCurrent().key == key {
			return listIter, true
		}
		listIter.Next()
	}
	return listIter, false
}

func (hash *openHash[K, V]) resize(newCapacity int) {
	oldTable := hash.table
	newTable := make([]ADTList.List[pair[K, V]], newCapacity)
	hash.table = newTable
	hash.capacity = newCapacity
	hash.occupied = 0
	hash.initializeTable()
	for _, list := range oldTable {
		list.Iterate(func(pair pair[K, V]) bool {
			hash.Put(pair.key, pair.value)
			return true
		})
	}
}
