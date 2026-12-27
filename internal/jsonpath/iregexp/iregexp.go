package iregexp

import (
	"regexp"
	"strings"
	"sync"
)

func iregexpString(ptn string) string {
	inClass := false
	escape := false
	lastIndex := 0
	var builder strings.Builder
	for i, r := range ptn {
		if escape {
			escape = false
			continue
		}
		switch r {
		case '\\':
			escape = true
		case '[':
			inClass = true
		case ']':
			inClass = false
		case '.':
			if !inClass {
				builder.WriteString(ptn[lastIndex:i])
				builder.WriteString(`[^\n\r]`)
				lastIndex = i + 1
			}
		}
	}
	if lastIndex == 0 {
		return ptn
	}
	if lastIndex < len(ptn) {
		builder.WriteString((ptn[lastIndex:]))
	}
	return builder.String()
}

// Compile compiles an I-Regexp (RFC 9485) pattern into a Go regular
// expression suitable for the JSONPath search() function: it matches anywhere
// in the subject.
func Compile(ptn string) (*regexp.Regexp, error) {
	return compileCached(ptn, false)
}

// CompileAnchored compiles an I-Regexp pattern so that it only matches the
// whole subject, as the JSONPath match() function requires.  Anchoring the
// pattern is the only reliable way to do this: finding the leftmost match and
// checking its extent fails for patterns such as a|ab on "ab".
func CompileAnchored(ptn string) (*regexp.Regexp, error) {
	return compileCached(ptn, true)
}

type cacheKey struct {
	ptn      string
	anchored bool
}

type cacheEntry struct {
	re  *regexp.Regexp
	err error
}

// maxCacheSize is the number of patterns the cache can hold.  A query rarely
// uses more than a few, but they can come from the document, as in
// $[?match(@.a, @.pattern)], so there can be any number of them.  A query
// cycling through more patterns than this compiles one for nearly every node,
// which makes it about 4 times slower, so the limit is generous: a pattern
// typically takes a few KB.
const maxCacheSize = 1024

// Compiled patterns are cached because the generic function path compiles
// the pattern for every node.  Failures are cached too, so an invalid pattern
// is not recompiled for every node either.
//
// The cache is shared by all the queries of the process, which may run
// concurrently, so cacheMu must be held to access it.
var (
	cacheMu sync.Mutex
	cache   = map[cacheKey]cacheEntry{}
)

func compileCached(ptn string, anchored bool) (*regexp.Regexp, error) {
	key := cacheKey{ptn, anchored}
	cacheMu.Lock()
	entry, ok := cache[key]
	cacheMu.Unlock()
	if ok {
		return entry.re, entry.err
	}
	goPtn := iregexpString(ptn)
	if anchored {
		goPtn = "^(?:" + goPtn + ")$"
	}
	// Compile without holding the lock, so that a big pattern does not hold up
	// other queries.  At worst two of them compile the same pattern.
	re, err := regexp.Compile(goPtn)
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if len(cache) >= maxCacheSize {
		// Start again rather than track which patterns are in use: those that
		// are will be back after one compilation each.
		clear(cache)
	}
	cache[key] = cacheEntry{re, err}
	return re, err
}
