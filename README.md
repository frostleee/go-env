# Go Env

Read environment variables as strings, integers, booleans, or floats with explicit defaults.

[![Latest release](https://img.shields.io/github/v/release/frostleee/go-env)](https://github.com/frostleee/go-env/releases/latest) [![Tests coverage snapshot: 100%](https://img.shields.io/badge/tests%20coverage%20snapshot-100%25-brightgreen)](#tests) [![CI: master](https://github.com/frostleee/go-env/actions/workflows/test.yml/badge.svg?branch=master)](https://github.com/frostleee/go-env/actions/workflows/test.yml?query=branch%3Amaster) [![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

Use Go Env for small configuration values when a missing or unparseable value
should fall back to a default. It reads the process environment and uses the
standard library for conversions.

## Installation

Inside your Go module, install the published v1.0.2 release:

```sh
go get github.com/frostleee/go-env@v1.0.2
```

The module declares Go 1.13 as its minimum version.

## Quick start

Save this as `main.go` in your module, then run `go run .`:

```go
package main

import (
    "fmt"
    "os"

    env "github.com/frostleee/go-env"
)

func main() {
    const key = "GO_ENV_EXAMPLE_PORT"
    if err := os.Setenv(key, "8080"); err != nil {
        panic(err)
    }
    defer os.Unsetenv(key)

    fmt.Println(env.Get(key).Int(3000))

    settings := env.NewEnvironment()
    fmt.Println(settings.GetEnv(key).Int(3000))
}
```

Output:

```text
8080
8080
```

## Public API

The package name is `env`, and its public types are `Env` and `Environment`.

| Function or method | Result | Behavior |
| --- | --- | --- |
| `Get(key string)` | `*Env` | Convenience wrapper around `NewEnv`. |
| `NewEnv(key string)` | `*Env` | Reads the key from the current process environment. |
| `NewEnvironment()` | `*Environment` | Creates an environment reader. |
| `(*Environment).GetEnv(key string)` | `*Env` | Delegates to `NewEnv`, reading the current value on every call. |
| `(*Env).String(def string)` | `string` | Returns the stored string, or `def` if the key was absent. |
| `(*Env).Int(def int)` | `int` | Converts with `strconv.Atoi`, or returns `def`. |
| `(*Env).Bool(def bool)` | `bool` | Converts with `strconv.ParseBool`, or returns `def`. |
| `(*Env).Float32(def float32)` | `float32` | Converts with `strconv.ParseFloat` at 32-bit precision, or returns `def`. |
| `(*Env).Float64(def float64)` | `float64` | Converts with `strconv.ParseFloat` at 64-bit precision, or returns `def`. |

### Defaults and empty values

| Environment value | `String(def)` | `Int`, `Bool`, `Float32`, `Float64` |
| --- | --- | --- |
| Key absent | `def` | `def` |
| Key present with an empty string | `""` | `def` |
| Key present with a valid value for the requested type | Original string | Parsed value |
| Key present with an invalid value for the requested type | Original string | `def` |

Conversion methods return a value rather than an error. A conversion error,
including an out-of-range number, selects the supplied default. For booleans,
Go's `strconv.ParseBool` accepts `1`, `t`, `T`, `TRUE`, `true`, `True`, `0`, `f`,
`F`, `FALSE`, `false`, and `False`.

`Get`, `NewEnv`, and `GetEnv` each read the environment when called, without a
cache. The returned `*Env` holds that value: changing the environment later does
not change an existing `*Env`. Read the key again to obtain its new value.

### Compatibility

v1.0.2 preserves the public types and methods from v1.0.1 and restores convenient
chains such as `env.Get(key).Int(defaultValue)`. `Get` returns `*Env`; v1.0.0 code
that explicitly expected `*Environment` from `Get` must be adapted.

## Tests

From the repository root:

```sh
go test ./...
go test -race ./...
go vet ./...
go test -cover ./...
```

The tests cover public readers, conversion defaults, missing and explicitly
empty values, invalid input, repeated reads after environment changes, and a
runnable `ExampleGet`.

The test coverage badge is a **snapshot**, measured on 2026-11-28 at commit
[`daeab59`](https://github.com/frostleee/go-env/commit/daeab59b171c3661b7a79c52802b30f63ce88841)
(v1.0.2) using Go 1.21.0 on macOS arm64: `go test -cover ./...` reported
**100.0% of statements**. It is not a live coverage feed or a guarantee for future
changes; update it only after measuring coverage again.

The CI badge is live and follows the
[`Test` workflow on `master`](https://github.com/frostleee/go-env/actions/workflows/test.yml?query=branch%3Amaster).
That workflow runs `go test -v ./...` with Go 1.17 on Ubuntu for pushes and pull
requests. Race tests, vet, and coverage are separate local checks; the workflow
does not run them.

## License

[MIT License](LICENSE). Copyright (c) 2026 frostleee.
