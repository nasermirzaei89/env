package env

// LookupString extracts string value from env. If not set or empty, returns NotSetError.
func LookupString(key string) (string, error) {
	s, ok := lookupEnv(key)
	if !ok {
		return "", NotSetError{Key: key}
	}

	return s, nil
}

// GetString extracts string value from env. If not set or empty, returns default value.
func GetString(key, def string) string {
	v, err := LookupString(key)
	if err != nil {
		return def
	}

	return v
}

// MustGetString extracts string value from env. If not set or empty, it panics.
func MustGetString(key string) string {
	v, err := LookupString(key)
	if err != nil {
		panic(err)
	}

	return v
}
