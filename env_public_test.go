package env_test

import (
	"fmt"
	"os"
	"testing"

	env "github.com/frostleee/go-env"
)

// changeEnv restores both the value and whether the key originally existed.
// Keep this helper compatible with the module's Go 1.13 minimum.
func changeEnv(t *testing.T, key, value string, exists bool) func() {
	t.Helper()
	old, hadOld := os.LookupEnv(key)
	set := func(value string, exists bool) error {
		if exists {
			return os.Setenv(key, value)
		}
		return os.Unsetenv(key)
	}
	if err := set(value, exists); err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := set(old, hadOld); err != nil {
			t.Error(err)
		}
	}
}

func TestPublicReaders(t *testing.T) {
	settings := env.NewEnvironment()
	readers := []struct {
		name string
		read func(string) *env.Env
	}{
		{"Get", env.Get},
		{"NewEnv", env.NewEnv},
		{"GetEnv", settings.GetEnv},
	}
	cases := []struct {
		name   string
		value  string
		exists bool
		text   string
		valid  bool
	}{
		{"value", "1", true, "1", true},
		{"missing", "", false, "fallback", false},
		{"empty", "", true, "", false},
		{"invalid", "invalid", true, "invalid", false},
	}
	for _, reader := range readers {
		t.Run(reader.name, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					const key = "GO_ENV_PUBLIC_TEST_VALUE"
					defer changeEnv(t, key, tc.value, tc.exists)()
					value := reader.read(key)
					if got := value.String("fallback"); got != tc.text {
						t.Errorf("String = %q, want %q", got, tc.text)
					}
					wantInt, wantBool := 37, false
					wantFloat32, wantFloat64 := float32(2.5), 2.5
					if tc.valid {
						wantInt, wantBool = 1, true
						wantFloat32, wantFloat64 = 1, 1
					}
					if got := value.Int(37); got != wantInt {
						t.Errorf("Int = %v, want %v", got, wantInt)
					}
					if got := value.Bool(false); got != wantBool {
						t.Errorf("Bool = %v, want %v", got, wantBool)
					}
					if got := value.Float32(2.5); got != wantFloat32 {
						t.Errorf("Float32 = %v, want %v", got, wantFloat32)
					}
					if got := value.Float64(2.5); got != wantFloat64 {
						t.Errorf("Float64 = %v, want %v", got, wantFloat64)
					}
				})
			}
		})
	}
}

func TestGetEnvReadsCurrentEnvironment(t *testing.T) {
	const key = "GO_ENV_PUBLIC_TEST_CURRENT"
	defer changeEnv(t, key, "10", true)()
	settings := env.NewEnvironment()
	first := settings.GetEnv(key)
	if got := first.Int(99); got != 10 {
		t.Fatalf("initial Int = %d, want 10", got)
	}
	if err := os.Setenv(key, "20"); err != nil {
		t.Fatal(err)
	}
	if got := settings.GetEnv(key).Int(99); got != 20 {
		t.Errorf("updated Int = %d, want 20", got)
	}
	if got := first.Int(99); got != 10 {
		t.Errorf("previous value changed to %d, want 10", got)
	}
	if err := os.Unsetenv(key); err != nil {
		t.Fatal(err)
	}
	if got := settings.GetEnv(key).Int(99); got != 99 {
		t.Errorf("removed Int = %d, want 99", got)
	}
}

func ExampleGet() {
	const key = "GO_ENV_EXAMPLE_PORT"
	old, existed := os.LookupEnv(key)
	defer func() {
		if existed {
			if err := os.Setenv(key, old); err != nil {
				panic(err)
			}
		} else if err := os.Unsetenv(key); err != nil {
			panic(err)
		}
	}()
	if err := os.Setenv(key, "8080"); err != nil {
		panic(err)
	}
	fmt.Println(env.Get(key).Int(3000))
	// Output: 8080
}
