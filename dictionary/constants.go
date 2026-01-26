package dictionary

type state int

// Global
const (
	KEY_ERROR string = "The key does not exist in the dictionary"
)

// Hash (Global)
const (
	INITIAL_CAPACITY        int    = 8
	CAPACITY_MULTIPLIER     int    = 2
	ERROR_FINISHED_ITERATOR string = "The iterator has finished iterating"
)

// Closed Hash
const (
	EMPTY state = iota
	OCCUPIED
	DELETED
	LOAD_FACTOR_GROWTH float64 = 0.7
	LOAD_FACTOR_SHRINK float64 = 0.25
	FINISHED           int     = -1
)

// Open Hash
const (
	MAX_LOAD_FACTOR float64 = 1.0
)
