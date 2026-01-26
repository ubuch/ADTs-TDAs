package dictionary

import (
	"fmt"
	"github.com/spaolacci/murmur3"
)

// convertToBytes converts a comparable key into a byte slice for hashing.
func convertToBytes[K comparable](key K) []byte {
	return []byte(fmt.Sprintf("%v", key))
}

// hashIndex returns the table index for a given key using MurmurHash3.
// https://github.com/spaolacci/murmur3/tree/master
func hashIndex[K comparable](key K, capacity int) int {
	bytes := convertToBytes(key)
	hash := murmur3.Sum64(bytes)
	return int(hash % uint64(capacity))
}
