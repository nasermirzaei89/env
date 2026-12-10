package env

import "strings"

// LookupStringSlice extracts slice of string values with format "foo,bar,baz" from env.
// If not set or empty, returns NotSetError.
func LookupStringSlice(key string) ([]string, error) {
	s, ok := lookupEnv(key)
	if !ok {
		return nil, NotSetError{Key: key}
	}

	return strings.Split(s, ","), nil
}

// GetStringSlice extracts slice of string values with format "foo,bar,baz" from env.
// If not set or empty, returns default value.
func GetStringSlice(key string, def []string) []string {
	v, err := LookupStringSlice(key)
	if err != nil {
		return def
	}

	return v
}

// MustGetStringSlice extracts slice of string values with format "foo,bar,baz" from env.
// If not set or empty, it panics.
func MustGetStringSlice(key string) []string {
	v, err := LookupStringSlice(key)
	if err != nil {
		panic(err)
	}

	return v
}
