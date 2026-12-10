package env

import (
	"errors"
	"strconv"
)

// LookupInt extracts int value from env. If not set or empty, returns NotSetError.
// If the value cannot be parsed, returns InvalidValueError.
func LookupInt(key string) (int, error) {
	s, ok := lookupEnv(key)
	if !ok {
		return 0, NotSetError{Key: key}
	}

	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, InvalidValueError{Key: key, Value: s, Err: err}
	}

	return v, nil
}

// GetInt extracts int value from env. If not set or empty, returns default value.
// If the value is invalid, it panics.
func GetInt(key string, def int) int {
	v, err := LookupInt(key)
	if err == nil {
		return v
	}

	var notSetErr NotSetError
	if errors.As(err, &notSetErr) {
		return def
	}

	panic(err)
}

// MustGetInt extracts int value from env. If not set, empty, or invalid, it panics.
func MustGetInt(key string) int {
	v, err := LookupInt(key)
	if err != nil {
		panic(err)
	}

	return v
}
