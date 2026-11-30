package auth

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/iberdrola-cli/internal/output"
)

// Tests added after the independent verification of AUTH-01 part 1 (AGENTS.md
// §5.4: internal/auth is high risk, so it gets a verifier on top of the review
// gate). Each one pins a hole the verifier reproduced.

// TestStoreRejectsACredentialTooShortToRedact closes the hole between the
// redaction floor and the store: a value below minSecretLen could be stored but
// never masked, so the package would keep something it cannot protect. The two
// numbers are now the same rule.
func TestStoreRejectsACredentialTooShortToRedact(t *testing.T) {
	setActiveStore(&fakeStore{})

	if err := StorePassword(SourceDatadis, "u", "abc"); err == nil {
		t.Fatal("want an error: a 3-character credential cannot be redacted")
	} else if code := output.ExitCodeFor(err); code != output.ExitUsage {
		t.Errorf("exit code = %d, want %d (usage)", code, output.ExitUsage)
	}
	if err := StorePassword(SourceDatadis, "u", "abcd"); err != nil {
		t.Fatalf("a credential at the floor must be accepted: %v", err)
	}
}

// TestStoreRejectsABlankUserForAPassword pins the other half of the barrier: an
// account credential without an account is not a credential.
func TestStoreRejectsABlankUserForAPassword(t *testing.T) {
	setActiveStore(&fakeStore{})
	for _, user := range []string{"", " ", "\t"} {
		if err := StorePassword(SourceDatadis, user, "abcdef"); err == nil {
			t.Errorf("want an error for blank user %q", user)
		}
	}
}

// TestCredentialJSONNeverCarriesTheSecret makes the leak impossible by design:
// json.Marshal on a Credential is what --json, a log line or an MCP tool would
// reach for, so it must not be the path that prints a value or an account name.
func TestCredentialJSONNeverCarriesTheSecret(t *testing.T) {
	const secret = "json-marshal-must-not-leak-77c1"
	cred := Credential{
		Source: SourceDatadis, Kind: KindPassword, User: "titular@example.com",
		Password: Secret(secret), StoredAt: time.Now().UTC(),
	}
	b, err := json.Marshal(cred)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	out := string(b)
	if strings.Contains(out, secret) {
		t.Fatalf("json.Marshal leaked the secret: %s", out)
	}
	if strings.Contains(out, "titular@example.com") {
		t.Fatalf("json.Marshal leaked the account name: %s", out)
	}
	if !strings.Contains(out, `"has_secret":true`) {
		t.Errorf("the public shape must say a secret exists: %s", out)
	}
}

// TestLoadRejectsABlobFromAnotherSource pins the corrupt-but-parseable case: a
// blob planted under the wrong key, or a writer bug, must not be served as a
// valid credential for that source.
func TestLoadRejectsABlobFromAnotherSource(t *testing.T) {
	blob, err := marshalCredential(Credential{
		Source: SourceIDE, Kind: KindPassword, User: "u", Password: Secret("otra-fuente-9a8b"),
		StoredAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	setActiveStore(&fakeStore{values: map[string]string{
		keyringService + "\x00" + SourceDatadis: blob,
	}})

	if _, err := Load(SourceDatadis); err == nil {
		t.Fatal("want an error when the blob names another source")
	} else if code := output.ExitCodeFor(err); code != output.ExitInternal {
		t.Errorf("exit code = %d, want %d (internal)", code, output.ExitInternal)
	}
}

// TestLoadRejectsABlobWithoutAUsableValue pins the empty-but-valid JSON case: a
// truncated write can leave a well-formed blob with no secret, and handing that
// to a source client would fail in a much more confusing place.
func TestLoadRejectsABlobWithoutAUsableValue(t *testing.T) {
	setActiveStore(&fakeStore{values: map[string]string{
		keyringService + "\x00" + SourceDatadis: `{"source":"datadis","kind":"password","user":"u"}`,
	}})

	if _, err := Load(SourceDatadis); err == nil {
		t.Fatal("want an error for a blob with no secret")
	}
}
