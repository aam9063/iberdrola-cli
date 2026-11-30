package auth

import (
	"regexp"
	"sort"
	"strings"
	"sync"
)

// redactedPlaceholder replaces any secret text that is about to leave the
// package. One literal string keeps the redaction grepping simple.
const redactedPlaceholder = "[redacted]"

// minSecretLen is how long a value must be before the registry accepts it as
// a secret. A very short string would mask ordinary words everywhere it
// appears (Redact is substring-based), so there is a floor; but the floor and
// the store's own validation are the same number, which is the point: every
// credential this package is willing to KEEP can be masked. A value below the
// floor is rejected at store time instead of being kept unprotected.
const minSecretLen = 4

// maxRegisteredSecrets bounds the registry. A run logs in to three sources
// at most, so the limit only guards against a pathological caller.
const maxRegisteredSecrets = 1024

// secretRegistry holds the secret values known to this process so any error
// or message can be scrubbed of them before it leaves the package.
var secretRegistry = struct {
	mu     sync.RWMutex
	values map[string]struct{}
}{values: map[string]struct{}{}}

// RegisterSecret marks v (a password, a session token, a cookie) for
// redaction: every later Redact call replaces occurrences of it with
// [redacted]. It reports whether v qualifies; values shorter than
// minSecretLen are refused so ordinary text is never masked wholesale.
func RegisterSecret(v string) bool {
	v = strings.TrimSpace(v)
	if len(v) < minSecretLen {
		return false
	}
	secretRegistry.mu.Lock()
	defer secretRegistry.mu.Unlock()
	if len(secretRegistry.values) >= maxRegisteredSecrets {
		return false
	}
	secretRegistry.values[v] = struct{}{}
	return true
}

// Redact returns s with every registered secret and every secret-shaped
// fragment replaced by [redacted]. Error constructors of this package call it
// on everything they build, so the guarantee is exercised exactly as it runs.
func Redact(s string) string {
	secretRegistry.mu.RLock()
	values := make([]string, 0, len(secretRegistry.values))
	for v := range secretRegistry.values {
		values = append(values, v)
	}
	secretRegistry.mu.RUnlock()

	// Longest first, and in a stable order: with overlapping secrets (`abc=` +
	// `abcdef`) masking the shortest first leaves a fragment of the longest
	// visible, and iterating a map made the result depend on the run.
	sort.Slice(values, func(i, j int) bool {
		if len(values[i]) != len(values[j]) {
			return len(values[i]) > len(values[j])
		}
		return values[i] < values[j]
	})
	for _, v := range values {
		for _, stub := range splitSecretStub(v) {
			s = strings.ReplaceAll(s, stub, redactedPlaceholder)
		}
	}

	for _, rule := range structuralSecretPatterns {
		s = rule.re.ReplaceAllString(s, rule.repl)
	}
	return s
}

// splitSecretStub yields the substrings of v that Redact masks. A full-value
// mask alone cannot cover compound values such as a cookie header, where the
// surrounding framework may print only the value part, so both halves of a
// name=value secret are masked independently.
func splitSecretStub(v string) []string {
	stubs := []string{v}
	if _, value, ok := strings.Cut(v, "="); ok && value != "" {
		stubs = append(stubs, value)
	}
	return stubs
}

// structuralSecretPatterns redact secret shapes even when the concrete value
// was never registered: a source can hand us a fresh token inside a response
// at any moment. The list is ordered and each rule carries its replacement —
// the JWT shape runs first so a Bearer header becomes "Bearer [redacted]" and
// never double-masks, and the cookie rules keep their "Cookie:" prefix so the
// masked line stays readable. Character classes deliberately exclude "[" so
// an already-masked fragment ("[redacted]") cannot be matched again. The JWT
// rule mirrors scripts/check.sh, whose testdata scan uses the same shape.
var structuralSecretPatterns = []secretRule{
	{regexp.MustCompile(`eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{5,}`), redactedPlaceholder},
	{regexp.MustCompile(`(?i)\b(bearer|basic)\s+[A-Za-z0-9._-]{8,}`), "${1} [redacted]"},
	{regexp.MustCompile(`(?i)(password=)[^&\s"'<>]+`), "${1}[redacted]"},
	{regexp.MustCompile(`(?i)((?:set-)?cookie:[\t ]*)([^\r\n]*)`), "${1}[redacted]"},
}

// secretRule pairs one structural secret shape with its replacement.
type secretRule struct {
	re   *regexp.Regexp
	repl string
}
