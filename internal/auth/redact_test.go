package auth

import (
	"strings"
	"sync"
	"testing"
)

func TestRedactRemovesRegisteredSecrets(t *testing.T) {
	withFakeSecretRegistered(t)

	for _, tc := range []struct {
		name string
		in   string
		want string
	}{
		{"password", "login failed for fnp4ssw0rd-x1y2z3", "login failed for [redacted]"},
		{"token", "authtoken=fnt0k3n-9ab8c7d6e5f4a3b2c1 sent", "authtoken=[redacted] sent"},
		{"cookie", "Cookie: fnc00k13=n0t-a-r3al-5735510n; Path=/", "Cookie: [redacted]"},
		{"several at once", "fnp4ssw0rd-x1y2z3 AND fnt0k3n-9ab8c7d6e5f4a3b2c1",
			"[redacted] AND [redacted]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Redact(tc.in); got != tc.want {
				t.Fatalf("Redact:\n got %q\nwant %q", got, tc.want)
			}
		})
	}
}

func TestRedactLeavesCleanTextAlone(t *testing.T) {
	clean := "auth: system keyring is not available on this machine"
	if got := Redact(clean); got != clean {
		t.Fatalf("Redact changed clean text: %q", got)
	}
	if got := Redact(""); got != "" {
		t.Fatalf("Redact(\"\") = %q, want empty", got)
	}
}

func TestRedactStructuralPatterns(t *testing.T) {
	// Structural shapes are redacted even without registration, so a secret
	// nobody registered yet (for example the token inside a set-cookie from
	// a source) still never travels inside an error.
	cases := [][3]string{
		{"jwt", "response: " + "eyJhbGciOiJIUzUxMiJ9.eyJzdWIiOiJmYWtlc3BpbiJ9.gc2lnX21hcmtlcl9mYWtlXzE",
			"response: [redacted]"},
		{"bearer", "Authorization: Bearer eyJhbGciOiJIUzUxMiJ9.eyJzdWIiOiJmYWtlc3BpbiJ9.gc2lnX21hcmtlcl9mYWtlXzE",
			"Authorization: Bearer [redacted]"},
		{"password form", "parsed password=hunter2u2extra&next=/",
			"parsed password=[redacted]&next=/"},
		{"cookie header", "got Set-Cookie: SESSION=verylongsessionvalue1; HttpOnly",
			"got Set-Cookie: [redacted]"},
	}
	for _, tc := range cases {
		t.Run(tc[0], func(t *testing.T) {
			if got := Redact(tc[1]); got != tc[2] {
				t.Fatalf("Redact:\n got %q\nwant %q", got, tc[2])
			}
		})
	}
}

func TestRegisterSecretGuards(t *testing.T) {
	clearSecretsForTest()
	if RegisterSecret("abc") {
		t.Error("short strings must not enter the registry (they would mask ordinary text)")
	}
	if RegisterSecret("") {
		t.Error("empty strings must not enter the registry")
	}
}

// clearSecretsForTest empties the synthetic secret registry so tests that
// register fakes never leak registration into each other.
func clearSecretsForTest() {
	secretRegistry.mu.Lock()
	secretRegistry.values = map[string]struct{}{}
	secretRegistry.mu.Unlock()
}

func TestRedactConcurrentRegistration(t *testing.T) {
	clearSecretsForTest()
	defer clearSecretsForTest()

	var wg sync.WaitGroup
	values := []string{"fnc0ncur1-c3cret-a", "fnc0ncur1-c3cret-b", "fnc0ncur1-c3cret-c"}
	for _, v := range values {
		wg.Add(1)
		go func(v string) {
			defer wg.Done()
			RegisterSecret(v)
		}(v)
	}
	wg.Wait()
	got := Redact("mixed fnc0ncur1-c3cret-a fnc0ncur1-c3cret-b fnc0ncur1-c3cret-c")
	if strings.Contains(got, "fnc0ncur1") {
		t.Fatalf("concurrent registrations were not applied: %q", got)
	}
}
