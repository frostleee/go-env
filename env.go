package env

import (
	"os"
	"strconv"
)

type Env struct {
	key    string
	value  string
	exists bool
}

func NewEnv(key string) *Env {
	env := &Env{key: key}
	env.value, env.exists = os.LookupEnv(env.key)
	return env
}

// Get reads key from the environment, like NewEnv.
func Get(key string) *Env {
	return NewEnv(key)
}

func (env *Env) String(def string) string {
	if !env.exists {
		return def
	}
	return env.value
}

func (env *Env) Int(def int) int {
	if !env.exists {
		return def
	}

	if value, err := strconv.Atoi(env.value); err == nil {
		return value
	}
	return def
}

func (env *Env) Bool(def bool) bool {
	if !env.exists {
		return def
	}

	if value, err := strconv.ParseBool(env.value); err == nil {
		return value
	}
	return def
}

func (env *Env) Float64(def float64) float64 {
	if !env.exists {
		return def
	}

	if value, err := strconv.ParseFloat(env.value, 64); err == nil {
		return value
	}
	return def
}

func (env *Env) Float32(def float32) float32 {
	if !env.exists {
		return def
	}

	if value, err := strconv.ParseFloat(env.value, 32); err == nil {
		return float32(value)
	}
	return def
}

// Environment provides access to environment variables without caching them.
type Environment struct{}

func NewEnvironment() *Environment {
	return &Environment{}
}

// GetEnv reads the current value of key on every call.
func (env *Environment) GetEnv(key string) *Env {
	return NewEnv(key)
}
