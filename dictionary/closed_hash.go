package dictionary

type hashEntry[K, V comparable] struct {
	key   K
	value V
	state state
}

type closedHash[K, V comparable] struct {
	table    []hashEntry[K, V]
	capacity int
	occupied int
	deleted  int
}

func CreateClosedHash[K, V comparable]() Dictionary[K, V] {
	hash := new(closedHash[K, V])
	hash.table = make([]hashEntry[K, V], INITIAL_CAPACITY)
	hash.capacity = INITIAL_CAPACITY
	return hash
}

func (hash *closedHash[K, V]) Put(key K, value V) {
	if float64(hash.occupied+hash.deleted)/float64(hash.capacity) > LOAD_FACTOR_GROWTH {
		hash.resize(hash.capacity * CAPACITY_MULTIPLIER)
	}
	slot := hash.findSlot(key)
	if slot.state != OCCUPIED {
		if slot.state == DELETED {
			hash.deleted--
		}
		slot.key = key
		slot.state = OCCUPIED
		hash.occupied++
	}
	slot.value = value
}

func (hash *closedHash[K, V]) Contains(key K) bool {
	slot := hash.findSlot(key)
	return slot.state == OCCUPIED
}

func (hash *closedHash[K, V]) Get(key K) V {
	slot := hash.findSlot(key)
	if slot.state != OCCUPIED {
		panic(KEY_ERROR)
	}
	return slot.value
}

func (hash *closedHash[K, V]) Delete(key K) V {
	slot := hash.findSlot(key)
	if slot.state != OCCUPIED {
		panic(KEY_ERROR)
	}
	slot.state = DELETED
	hash.occupied--
	hash.deleted++
	if float64(hash.occupied+hash.deleted)/float64(hash.capacity) < LOAD_FACTOR_SHRINK && hash.capacity > INITIAL_CAPACITY {
		hash.resize(hash.capacity / CAPACITY_MULTIPLIER)
	}
	return slot.value
}

func (hash *closedHash[K, V]) Size() int {
	return hash.occupied
}

func (hash *closedHash[K, V]) Iterate(visit func(K, V) bool) {
	for _, entry := range hash.table {
		if entry.state != OCCUPIED {
			continue
		}
		if !visit(entry.key, entry.value) {
			return
		}
	}
}

func (hash *closedHash[K, V]) Iterator() DictionaryIterator[K, V] {
	iterator := new(closedHashIterator[K, V])
	iterator.hash = hash
	iterator.index = -1
	iterator.findNext()
	return iterator
}

// findSlot returns the slot where the key is or should be inserted.
func (hash *closedHash[K, V]) findSlot(key K) *hashEntry[K, V] {
	index := hashIndex(key, hash.capacity)
	var firstDeletedSlot *hashEntry[K, V]
	for i := 0; i < hash.capacity; i++ {
		entry := &hash.table[index]
		if entry.state == DELETED && firstDeletedSlot == nil {
			firstDeletedSlot = entry
		}
		if entry.state == EMPTY || (entry.state == OCCUPIED && entry.key == key) {
			if entry.state == EMPTY && firstDeletedSlot != nil {
				return firstDeletedSlot
			}
			return entry
		}
		index = (index + 1) % hash.capacity
	}
	return firstDeletedSlot
}

func (hash *closedHash[K, V]) resize(newCapacity int) {
	oldTable := hash.table
	newTable := make([]hashEntry[K, V], newCapacity)
	hash.table = newTable
	hash.capacity = newCapacity
	hash.occupied, hash.deleted = 0, 0
	for _, entry := range oldTable {
		if entry.state != OCCUPIED {
			continue
		}
		hash.Put(entry.key, entry.value)
	}
}
