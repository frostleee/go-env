# Go Env #
[![Test Status](https://github.com/frostleee/go-env/actions/workflows/test.yml/badge.svg)](https://github.com/frostleee/go-env/actions/)

This package to make it easy to work with env

**Install**
```bash
go get github.com/frostleee/go-env
```

**Example usage**
```go
package main

import (
    "fmt"
    "os"

    "github.com/frostleee/go-env"
)

func main() {
    if err := os.Setenv("ENV_EXAMPLE", "123123"); err != nil {
        panic(err)
    }
    defer os.Unsetenv("ENV_EXAMPLE")

    fmt.Println(env.Get("ENV_EXAMPLE").Int(133))
}
```

Output: **123123**

```go
env.Get("ENV_EXAMPLE").Int(133)
env.Get("ENV_EXAMPLE").String("default value")
env.Get("ENV_EXAMPLE").Bool(false)
env.Get("ENV_EXAMPLE").Float32(3.1415927)
env.Get("ENV_EXAMPLE").Float64(3.141592653589793)
```

`Get(key)` is a convenience wrapper around `NewEnv(key)` and returns `*Env`.
It restores chains such as `env.Get(key).Int(defaultValue)`, but does not restore
compatibility with v1.0.0 code that explicitly expected `*Environment` from `Get`.
The public types and methods from v1.0.1 remain available:

```go
value := env.NewEnv("PORT").Int(8080)
settings := env.NewEnvironment()
value = settings.GetEnv("PORT").Int(value)
```

Each call to `Get`, `NewEnv`, or `GetEnv` reads the current environment without
caching. The returned `*Env` holds the value read at that time.
For an absent key, every conversion returns its default. An explicitly empty
value stays empty with `String`, while numeric and boolean conversions return
their defaults on empty or invalid input.
