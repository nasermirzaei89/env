package env

import (
	"errors"
	"strconv"
)

// LookupUint64 extracts uint64 value from env. If not set or empty, returns NotSetError.
// If the value cannot be parsed, returns InvalidValueError.
func LookupUint64(key string) (uint64, error) {
	s, ok := lookupEnv(key)
	if !ok {
		return 0, NotSetError{Key: key}
	}

	v, err := strconv.ParseUint(s, decimalBase, bitSize64)
	if err != nil {
		return 0, InvalidValueError{Key: key, Value: s, Err: err}
	}

	return v, nil
}

// GetUint64 extracts uint64 value from env. If not set or empty, returns default value.
// If the value is invalid, it panics.
func GetUint64(key string, def uint64) uint64 {
	v, err := LookupUint64(key)
	if err == nil {
		return v
	}

	var notSetErr NotSetError
	if errors.As(err, &notSetErr) {
		return def
	}

	panic(err)
}

// MustGetUint64 extracts uint64 value from env. If not set, empty, or invalid, it panics.
func MustGetUint64(key string) uint64 {
	v, err := LookupUint64(key)
	if err != nil {
		panic(err)
	}

	return v
}
