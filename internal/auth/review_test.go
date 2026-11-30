package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/aam9063/iberdrola-cli/internal/output"
)

// Tests added by the review of AUTH-01 part 1. Each one pins a defect that the
// reviewer reproduced against the first version of this package.

// TestRedactOverlappingRegisteredSecretsIsDeterministicAndComplete pins two
// defects: the registry was iterated as a map, so with two overlapping values
// the result depended on the run (a fragment of the longer one survived in a
// small percentage of executions), and masking the shorter first left that
// fragment visible. A cookie whose value contains another source's token is the
// realistic shape.
func TestRedactOverlappingRegisteredSecretsIsDeterministicAndComplete(t *testing.T) {
	clearSecretsForTest()
	defer clearSecretsForTest()

	const long = "aaaaBBBB1234xyzt"
	const short = "BBBB1234xy"
	RegisterSecret(long)
	RegisterSecret(short)

	for i := 0; i < 200; i++ {
		if got := Redact("ctx " + long + " end"); got != "ctx [redacted] end" {
			t.Fatalf("run %d: Redact left a fragment: %q", i, got)
		}
	}
}

// TestLoadWithCorruptBlobIsTypedInternal pins the path a damaged keyring entry
// takes: a blob that is not valid JSON is an internal error (exit 1) with a
// message that says what to do, and it never echoes a fragment of the blob.
func TestLoadWithCorruptBlobIsTypedInternal(t *testing.T) {
	setActiveStore(&fakeStore{values: map[string]string{
		keyringService + "\x00" + SourceDatadis: `{"source":`,
	}})

	_, err := Load(SourceDatadis)
	if err == nil {
		t.Fatal("want an error for a corrupt blob")
	}
	if code := output.ExitCodeFor(err); code != output.ExitInternal {
		t.Errorf("exit code = %d, want %d (internal)", code, output.ExitInternal)
	}
	if strings.Contains(err.Error(), "{") {
		t.Errorf("the message must not echo the blob, got %q", err.Error())
	}
}

// TestLoadRegistersLoadedSecretForRedaction pins the leak the review found: the
// value was registered only when it was written, so in a fresh process (login
// in one run, consume in the next) a message quoting the value escaped
// redaction untouched. The store below is preseeded, which is exactly that
// situation: nothing in this process went through StorePassword.
func TestLoadRegistersLoadedSecretForRedaction(t *testing.T) {
	clearSecretsForTest()
	defer clearSecretsForTest()

	const stored = "from-a-previous-run-4c1d2e"
	blob := `{"source":"datadis","kind":"password","user":"u","password":"` + stored + `","stored_at":"2026-11-30T10:00:00Z"}`
	setActiveStore(&fakeStore{values: map[string]string{
		keyringService + "\x00" + SourceDatadis: blob,
	}})

	if _, err := Load(SourceDatadis); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := Redact("boom " + stored + " boom"); strings.Contains(got, stored[:8]) {
		t.Fatalf("a credential read from the keyring must be registered for redaction, got %q", got)
	}
}

// TestStatusAtExpiryBoundary pins the exact instant: a credential that expires
// now is expired. It also keeps the clock injectable, so the boundary is tested
// without sleeping.
func TestStatusAtExpiryBoundary(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	stored := now.Add(-time.Hour)

	cases := []struct {
		name      string
		expiresAt time.Time
		want      bool
	}{
		{"expires exactly now", now, true},
		{"expires in a minute", now.Add(time.Minute), false},
		{"already expired", now.Add(-time.Minute), true},
		{"no expiry", time.Time{}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cred := Credential{Source: SourceDatadis, Kind: KindSession, Token: Secret(fakeToken), StoredAt: stored, ExpiresAt: tc.expiresAt}
			blob, err := marshalCredential(cred)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			setActiveStore(&fakeStore{values: map[string]string{keyringService + "\x00" + SourceDatadis: blob}})

			status, err := StatusAt(SourceDatadis, now)
			if err != nil {
				t.Fatalf("StatusAt: %v", err)
			}
			if status.Expires != tc.want {
				t.Errorf("Expires = %v, want %v", status.Expires, tc.want)
			}
		})
	}
}

// TestStoreRejectsABlankCredential pins the barrier: a whitespace-only value is
// an empty credential, not a valid one.
func TestStoreRejectsABlankCredential(t *testing.T) {
	setActiveStore(&fakeStore{})
	if err := StoreSession(SourceDatadis, "   ", time.Now().Add(time.Hour)); err == nil {
		t.Fatal("want an error for a blank credential")
	}
}
