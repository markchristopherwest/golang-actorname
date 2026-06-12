/*
actorname: test of library for generating human-readable, random names
for objects (e.g. hostnames, containers, blobs)

Copyright 2014 Mark Christopher West <markchristopherwest@gmail.com>

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package actorname

import (
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
)

// testLogger routes package logs into t.Log so `go test -v` shows the
// library's slog output interleaved with test progress, and restores the
// silent logger when the test finishes.
func testLogger(t *testing.T) {
	t.Helper()
	SetLogger(slog.New(slog.NewTextHandler(testWriter{t}, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { SetLogger(nil) })
}

type testWriter struct{ t *testing.T }

func (w testWriter) Write(p []byte) (int, error) {
	w.t.Log(strings.TrimRight(string(p), "\n"))
	return len(p), nil
}

func TestNamesAreUnique(t *testing.T) {
	// Guards against the duplicate-entry regression (kathy lee-gifford
	// appeared twice in the original list, skewing the distribution).
	seen := make(map[string]struct{}, len(names))
	for _, n := range names {
		if _, dup := seen[n]; dup {
			t.Errorf("duplicate name in list: %q", n)
		}
		seen[n] = struct{}{}
	}
}

func TestNamesAreWellFormed(t *testing.T) {
	for _, n := range names {
		if n == "" {
			t.Fatal("empty name in list")
		}
		if n != strings.ToLower(n) {
			t.Errorf("name %q is not lowercase", n)
		}
		if strings.ContainsAny(n, forbiddenSeparatorChars) {
			t.Errorf("name %q contains a forbidden separator character", n)
		}
		if len(strings.Split(n, " ")) < 2 {
			t.Errorf("name %q has fewer than 2 tokens; 1-word generation relies on >= 2", n)
		}
	}
}

func TestName(t *testing.T) {
	testLogger(t)
	for i := 0; i < 100; i++ {
		n := Name()
		found := false
		for _, want := range names {
			if n == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("Name() returned %q, which is not in the names list", n)
		}
	}
}

func TestGenerate(t *testing.T) {
	testLogger(t)

	tests := []struct {
		name      string
		words     int
		separator string
		check     func(t *testing.T, got string)
	}{
		{
			name: "zero words falls back to default", words: 0, separator: "-",
			check: func(t *testing.T, got string) {
				if got == "" {
					t.Fatal("got empty name")
				}
			},
		},
		{
			name: "one word returns surname only", words: 1, separator: "-",
			check: func(t *testing.T, got string) {
				if got == "" || strings.Contains(got, " ") {
					t.Fatalf("expected single token, got %q", got)
				}
			},
		},
		{
			name: "two words default separator", words: 2, separator: "-",
			check: func(t *testing.T, got string) {
				if strings.Contains(got, " ") {
					t.Fatalf("space leaked into output: %q", got)
				}
				if !strings.Contains(got, "-") {
					t.Fatalf("expected hyphen-joined name, got %q", got)
				}
			},
		},
		{
			name: "custom separator replaces spaces and internal hyphens", words: 2, separator: ":",
			check: func(t *testing.T, got string) {
				if strings.ContainsAny(got, " -") {
					t.Fatalf("separator not applied everywhere: %q", got)
				}
			},
		},
		{
			name: "empty separator concatenates", words: 2, separator: "",
			check: func(t *testing.T, got string) {
				if strings.ContainsAny(got, " -") {
					t.Fatalf("expected fully concatenated name, got %q", got)
				}
			},
		},
		{
			name: "excess words clamps instead of panicking", words: 10, separator: "-",
			check: func(t *testing.T, got string) {
				if got == "" {
					t.Fatal("got empty name")
				}
			},
		},
		{
			name: "negative words falls back to defaults", words: -1, separator: "-",
			check: func(t *testing.T, got string) {
				if got == "" {
					t.Fatal("lenient Generate must never return empty")
				}
			},
		},
		{
			name: "forbidden separator falls back to defaults", words: 2, separator: "~",
			check: func(t *testing.T, got string) {
				if got == "" || strings.Contains(got, "~") {
					t.Fatalf("forbidden separator leaked or empty output: %q", got)
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Run each case across many draws so every name in the list
			// (including hyphenated and 3-token ones) gets exercised.
			for i := 0; i < 200; i++ {
				tc.check(t, Generate(tc.words, tc.separator))
			}
		})
	}
}

// TestPetName preserves the original repo's smoke test verbatim in spirit:
// any word count 0..9 must produce a non-empty name.
func TestPetName(t *testing.T) {
	for i := 0; i < 10; i++ {
		if name := Generate(i, "-"); name == "" {
			t.Fatalf("Did not generate a %d-word name, '%s'", i, name)
		}
	}
}

func TestGenerateWithOptionsValidation(t *testing.T) {
	testLogger(t)

	cases := []struct {
		name string
		opts Options
	}{
		{"negative words", Options{Words: -1, Separator: "-"}},
		{"negative letters", Options{Words: 2, Separator: "-", Letters: -3}},
		{"tilde separator", Options{Words: 2, Separator: "~"}},
		{"asterisk separator", Options{Words: 2, Separator: "*"}},
		{"forbidden char inside longer separator", Options{Words: 2, Separator: "a*b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if out, err := GenerateWithOptions(tc.opts); err == nil {
				t.Fatalf("expected error, got %q", out)
			}
		})
	}
}

func TestGenerateWithOptionsLetters(t *testing.T) {
	testLogger(t)
	const max = 3
	for i := 0; i < 200; i++ {
		out, err := GenerateWithOptions(Options{Words: 2, Separator: ".", Letters: max})
		if err != nil {
			t.Fatal(err)
		}
		for _, word := range strings.Split(out, ".") {
			if utf8.RuneCountInString(word) > max {
				t.Fatalf("word %q exceeds %d letters in %q", word, max, out)
			}
		}
	}
}

func TestDeterminismWithSeed(t *testing.T) {
	// Two identical seeds must yield identical sequences; this is the
	// contract tests and reproducible builds rely on.
	const seed = 42
	draw := func() []string {
		SetSeed(seed)
		out := make([]string, 20)
		for i := range out {
			out[i] = Generate(2, "-")
		}
		return out
	}
	a, b := draw(), draw()
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("sequence diverged at %d: %q vs %q", i, a[i], b[i])
		}
	}
	// Restore non-deterministic behavior for any tests that run after.
	t.Cleanup(func() { SetSeed(time.Now().UnixNano()) })
}

func TestConcurrentGenerate(t *testing.T) {
	// Run with -race: the original package shared an unguarded rand source.
	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				if Generate(2, "-") == "" {
					t.Error("empty name under concurrency")
					return
				}
			}
		}()
	}
	wg.Wait()
}

func FuzzGenerateWithOptions(f *testing.F) {
	f.Add(2, "-", 0)
	f.Add(1, "", 4)
	f.Add(0, ":", 1)
	f.Fuzz(func(t *testing.T, words int, sep string, letters int) {
		out, err := GenerateWithOptions(Options{Words: words, Separator: sep, Letters: letters})
		if err != nil {
			return // invalid input correctly rejected
		}
		if out == "" {
			t.Fatalf("valid options produced empty output: words=%d sep=%q letters=%d", words, sep, letters)
		}
		if !strings.Contains(sep, " ") && strings.Contains(out, " ") {
			t.Fatalf("space leaked into output %q with separator %q", out, sep)
		}
	})
}

func BenchmarkGenerate(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = Generate(2, "-")
	}
}

func BenchmarkGenerateParallel(b *testing.B) {
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = Generate(2, "-")
		}
	})
}

func ExampleGenerate() {
	SetSeed(1) // deterministic output for the example only
	fmt.Println(Generate(2, "-"))
	// Output isn't asserted because the value depends on the seed/list pairing;
	// run `go test -run Example -v` to inspect.
}
