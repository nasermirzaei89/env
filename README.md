# Env

Small and strict environment variable helpers for Go.
Designed for microservices and containerized applications where configuration should be explicit, predictable, and fail-fast.

![Build Status](https://github.com/nasermirzaei89/env/actions/workflows/build.yml/badge.svg)
[![Go Report Card](https://goreportcard.com/badge/github.com/nasermirzaei89/env)](https://goreportcard.com/report/github.com/nasermirzaei89/env)
[![Codecov](https://codecov.io/gh/nasermirzaei89/env/branch/master/graph/badge.svg)](https://codecov.io/gh/nasermirzaei89/env)
[![Go Reference](https://pkg.go.dev/badge/github.com/nasermirzaei89/env.svg)](https://pkg.go.dev/github.com/nasermirzaei89/env)
[![awesome-go](https://awesome.re/badge.svg)](https://github.com/avelino/awesome-go#configuration)
[![License](https://img.shields.io/github/license/nasermirzaei89/env)](https://raw.githubusercontent.com/nasermirzaei89/env/master/LICENSE)

## Install

```sh
go get github.com/nasermirzaei89/env
```

## How values are read

- A variable that is **not set** and a variable that is **set to an empty string** (`FOO=""`) are treated the same way: both count as not set.
  This applies to every type, including strings and slices.
  So Kubernetes `value: ""` and Compose `FOO=${FOO}` fall back to the default.
- `GetXXX` returns the default value when the variable is not set or empty.
  It **panics** when the variable has a value that cannot be parsed (for example `abc` for an int).
- `MustGetXXX` panics when the variable is not set, empty, or invalid.
- `LookupXXX` returns `NotSetError` when the variable is not set or empty,
  and `InvalidValueError` when the value cannot be parsed.
- Bool values use [`strconv.ParseBool`](https://pkg.go.dev/strconv#ParseBool):
  `1`, `t`, `T`, `TRUE`, `true`, `True` are true, and `0`, `f`, `F`, `FALSE`, `false`, `False` are false.
  Any other value is invalid.
- If you need to read an empty string as a real value, use `os.LookupEnv`.

## Sample Usage

### With default value

```go
package main

import (
	"fmt"
	"time"

	"github.com/nasermirzaei89/env"
)

func main() {
	b := env.GetBool("A", true)
	fmt.Println(b) // true (default)

	f := env.GetFloat64("B", 14.5)
	fmt.Println(f) // 14.5 (default)

	i := env.GetInt("C", 12)
	fmt.Println(i) // 12 (default)

	s := env.GetString("B", "hi")
	fmt.Println(s) // hi (default)

	d := env.GetDuration("D", 5*time.Second)
	fmt.Println(d) // 5s (default)

	// With generics

	b2 := env.Get("A", true)
	fmt.Println(b2) // true (default)

	f2 := env.Get("B", 14.5)
	fmt.Println(f2) // 14.5 (default)

	i2 := env.Get("C", 12)
	fmt.Println(i2) // 12 (default)

	s2 := env.Get("B", "hi")
	fmt.Println(s2) // hi (default)

	d2 := env.Get("D", 5*time.Second)
	fmt.Println(d2) // 5s (default)
}
```

### Force setting environment

```go
package main

import (
	"fmt"
	"time"

	"github.com/nasermirzaei89/env"
)

func main() {
	s := env.MustGetString("HOME")
	fmt.Println(s) // /Users/nasermirzaei89

	s = env.MustGetString("NEW") // panics

	d := env.MustGetDuration("TIMEOUT")
	fmt.Println(d) // e.g. 30s

	d = env.MustGetDuration("NEW") // panics

	// Generics

	s2 := env.MustGet[string]("HOME")
	fmt.Println(s2) // /Users/nasermirzaei89

	s2 = env.MustGet[string]("NEW") // panics

	d2 := env.MustGet[time.Duration]("TIMEOUT")
	fmt.Println(d2) // e.g. 30s

	d2 = env.MustGet[time.Duration]("NEW") // panics
}
```

### Lookup with structured errors

`LookupXXX` returns the value and an `error`. Use `errors.As` to distinguish between a missing key (`NotSetError`) and an unparseable value (`InvalidValueError`).

```go
package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/nasermirzaei89/env"
)

func main() {
	// Typed lookup
	v, err := env.LookupInt("PORT")
	if err != nil {
		var notSet env.NotSetError
		var invalid env.InvalidValueError

		switch {
		case errors.As(err, &notSet):
			fmt.Printf("%q is not set\n", notSet.Key)
		case errors.As(err, &invalid):
			fmt.Printf("%q has invalid value %q: %v\n", invalid.Key, invalid.Value, invalid.Err)
		}
	} else {
		fmt.Println("PORT =", v)
	}

	// Generic lookup
	s, err := env.Lookup[string]("HOME")
	if err == nil {
		fmt.Println("HOME =", s)
	}
}
```

## Breaking changes

### v1.8.0

- `GetXXX` now panics when a variable has an invalid value. Before, it returned the default value.
- Bool now uses `strconv.ParseBool`. So `True`, `t`, and `T` are now true.
  An empty value and values like `yes` are no longer accepted (before, empty meant true and `yes` meant false).

### v1.8.1

- An empty value now counts as not set for every type.
  `GetXXX` returns the default value, and `MustGetXXX` panics.
  In v1.8.0, an empty value panicked in `GetXXX` for most types,
  returned an empty slice for slice types, and returned `""` for strings.

## Contributing

You can submit a [new issue](https://github.com/nasermirzaei89/env/issues/new) in
GitHub [issues](https://github.com/nasermirzaei89/env/issues).
Or you can [create a fork](https://help.github.com/articles/fork-a-repo), hack on your fork and when you're done create
a [pull request](https://help.github.com/articles/fork-a-repo#pull-requests), so that the code contribution can get
merged into the main package.
