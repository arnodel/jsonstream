package iregexp

import (
	"fmt"
	"sync"
	"testing"
)

func TestIRegexpString(t *testing.T) {
	type testCase struct {
		name string
		ire  string
		re   string
	}
	var testCases = []testCase{
		{
			name: "no dot",
			ire:  "hello",
			re:   "hello",
		},
		{
			name: "simple dot",
			ire:  ".",
			re:   `[^\n\r]`,
		},
		{
			name: "dot in character class",
			ire:  `[a-z.]`,
			re:   `[a-z.]`,
		},
		{
			name: "dot in and out of character class",
			ire:  `[a-z.].`,
			re:   `[a-z.][^\n\r]`,
		},
		{
			name: "escaped dot",
			ire:  `ab\.`,
			re:   `ab\.`,
		},
		{
			name: "escaped square brackets",
			ire:  `\[a-z.\]`,
			re:   `\[a-z[^\n\r]\]`,
		},
		{
			name: "two character classes",
			ire:  `[a-z.].[^xy].`,
			re:   `[a-z.][^\n\r][^xy][^\n\r]`,
		},
		{
			name: "opening square bracket in character class",
			ire:  `[a[b.].`,
			re:   `[a[b.][^\n\r]`,
		},
	}

	for _, c := range testCases {
		t.Run(c.name, func(t *testing.T) {
			re := iregexpString(c.ire)
			if re != c.re {
				t.Errorf("Expected %q, got %q", c.re, re)
			}
		})
	}
}

// The cache lives as long as the process, so it must not keep every pattern it
// has ever seen.
func TestCacheIsBounded(t *testing.T) {
	for i := range 10 * maxCacheSize {
		ptn := fmt.Sprintf("a%d", i)
		re, err := Compile(ptn)
		if err != nil {
			t.Fatal(err)
		}
		if !re.MatchString("x" + ptn) {
			t.Fatalf("%q does not match itself", ptn)
		}
		if len(cache) > maxCacheSize {
			t.Fatalf("%d patterns in the cache after compiling %d, want at most %d", len(cache), i+1, maxCacheSize)
		}
	}
}

// Queries running concurrently share the cache.  Without the lock the runtime
// stops the process with "concurrent map read and map write".
func TestCompileConcurrently(t *testing.T) {
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 2000 {
				// Some patterns are shared between goroutines, some are not.
				ptn := fmt.Sprintf("a%d", i+g%2)
				re, err := CompileAnchored(ptn)
				if err != nil {
					t.Error(err)
					return
				}
				if !re.MatchString(ptn) || re.MatchString("x"+ptn) {
					t.Errorf("wrong match for %q", ptn)
					return
				}
			}
		})
	}
	wg.Wait()
}
