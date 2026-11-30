package auth

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/iberdrola-cli/internal/output"
)

// Realistic synthetic secrets (docs/ARRANQUE.md §9 redaction test). They are
// invented, distinctive values whose prefixes of 4 and 6 characters do not
// occur as ordinary text, so the prefix-leak assertions below can be exact.
const (
	fakeToken    = "fnt0k3n-9ab8c7d6e5f4a3b2c1"
	fakePassword = "fnp4ssw0rd-x1y2z3"
	fakeCookie   = "fnc00k13=n0t-a-r3al-5735510n; Path=/"
	authErrDBUS  = "dbus: cannot authenticate secret=fnp4ssw0rd-x1y2z3 token=fnt0k3n-9ab8c7d6e5f4a3b2c1"
)

// noSecretPrefixes reports every leaked prefix of a secret longer than 3
// characters. Status and errors must not reveal a credential, not even a
// prefix (a prefix lets an offline attacker confirm guesses).
func noSecretPrefixes(secrets ...string) []string {
	parts := make([]string, 0, 4*len(secrets))
	for _, s := range secrets {
		if len(s) >= 6 {
			parts = append(parts, s[:4], s[:6])
		}
		parts = append(parts, s)
	}
	return parts
}

// assertNoSecrets fails the test when any leaked string appears in got.
func assertNoSecrets(t *testing.T, got string, secrets ...string) {
	t.Helper()
	for _, leak := range noSecretPrefixes(secrets...) {
		if strings.Contains(got, leak) {
			t.Fatalf("leaked secret fragment %q in output: %q", leak, got)
		}
	}
}

func withFakeSecretRegistered(t *testing.T) {
	t.Helper()
	for _, s := range []string{fakeToken, fakePassword, fakeCookie} {
		if !RegisterSecret(s) {
			t.Fatalf("RegisterSecret(%q) rejected a realistic synthetic secret", s)
		}
	}
	t.Cleanup(clearSecretsForTest)
}

func TestStoreAndLoadPasswordRoundTrip(t *testing.T) {
	resetStoreForTest(t)
	in := &fakeStore{}
	setActiveStore(in)

	if err := StorePassword(SourceDatadis, "usuario@ejemplo.test", fakePassword); err != nil {
		t.Fatalf("StorePassword: %v", err)
	}
	cred, err := Load(SourceDatadis)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cred.Kind != KindPassword {
		t.Errorf("Kind = %q, want %q", cred.Kind, KindPassword)
	}
	if cred.User != "usuario@ejemplo.test" {
		t.Errorf("User = %q, want usuario@ejemplo.test", cred.User)
	}
	if string(cred.Password) != fakePassword {
		t.Errorf("Password = %q, round-trip failed", cred.Password)
	}
	if cred.StoredAt.IsZero() {
		t.Error("StoredAt is zero")
	}
}

func TestStoreSessionRoundTripAndExpiry(t *testing.T) {
	resetStoreForTest(t)
	in := &fakeStore{}
	setActiveStore(in)

	future := time.Now().Add(2 * time.Hour)
	if err := StoreSession(SourceClientes, fakeToken, future); err != nil {
		t.Fatalf("StoreSession: %v", err)
	}
	cred, err := Load(SourceClientes)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cred.Kind != KindSession {
		t.Errorf("Kind = %q, want %q", cred.Kind, KindSession)
	}
	if string(cred.Token) != fakeToken {
		t.Errorf("Token = %q, round-trip failed", cred.Token)
	}
	if !cred.ExpiresAt.Equal(future) {
		t.Errorf("ExpiresAt = %v, want %v", cred.ExpiresAt, future)
	}

	// Expiry semantics: a past expiry means "looks expired"; a session
	// without an expiry never expires.
	st, err := Status(SourceClientes)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if st.Expires {
		t.Error("session expiring in 2h reported as expired")
	}
	if err := StoreSession(SourceClientes, fakeToken, time.Now().Add(-1*time.Hour)); err != nil {
		t.Fatalf("StoreSession(past): %v", err)
	}
	st, err = Status(SourceClientes)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if !st.Expires {
		t.Error("session expired 1h ago not reported as expired")
	}
}

func TestPasswordCredentialNeverExpires(t *testing.T) {
	resetStoreForTest(t)
	setActiveStore(&fakeStore{})
	if err := StorePassword(SourceIDE, "12345678A", fakePassword); err != nil {
		t.Fatalf("StorePassword: %v", err)
	}
	st, err := Status(SourceIDE)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if st.Expires {
		t.Error("password credential reported as expired")
	}
}

func TestLoadWithoutCredential(t *testing.T) {
	resetStoreForTest(t)
	setActiveStore(&fakeStore{})

	_, err := Load(SourceDatadis)
	if !errors.Is(err, ErrNoCredential) {
		t.Fatalf("Load missing: err = %v, want errors.Is(ErrNoCredential)", err)
	}
	if got, want := output.ExitCodeFor(err), output.ExitAuth; got != want {
		t.Fatalf("exit code = %d, want %d", got, want)
	}
	assertNoSecrets(t, err.Error(), fakeToken, fakePassword)
}

func TestStatusReportsExistenceWithoutValues(t *testing.T) {
	resetStoreForTest(t)
	in := &fakeStore{}
	setActiveStore(in)

	st, err := Status(SourceDatadis)
	if err != nil {
		t.Fatalf("Status on empty store: %v", err)
	}
	if st.Exists {
		t.Error("Status reports a credential that was never stored")
	}

	before := time.Now().Add(-time.Minute)
	if err := StorePassword(SourceDatadis, "usuario@ejemplo.test", fakePassword); err != nil {
		t.Fatalf("StorePassword: %v", err)
	}
	st, err = Status(SourceDatadis)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if !st.Exists {
		t.Error("Status.Exists = false, want true")
	}
	if st.Kind != KindPassword {
		t.Errorf("Status.Kind = %q, want %q", st.Kind, KindPassword)
	}
	if st.StoredAt.Before(before) {
		t.Errorf("Status.StoredAt = %v, predates the store call %v", st.StoredAt, before)
	}

	// The whole struct must carry no value and no value prefix, in any
	// format an error path or a debug log could accidentally use.
	for _, verb := range []string{"%v", "%+v", "%s", "%#v", "%q"} {
		got := fmt.Sprintf(verb, st)
		assertNoSecrets(t, got, fakePassword, fakeToken)
	}
	assertNoSecrets(t, fmt.Sprintf("%+v", st), "usuario@ejemplo.test")
}

func TestStatusWhenKeyringUnavailable(t *testing.T) {
	resetStoreForTest(t)
	withFakeSecretRegistered(t)
	setActiveStore(&fakeStore{getErr: errors.New(authErrDBUS)})

	_, err := Status(SourceDatadis)
	if err == nil {
		t.Fatal("Status succeeded although the backend failed")
	}
	var outErr *output.Error
	if !errors.As(err, &outErr) {
		t.Fatalf("Status error is not typed: %T %v", err, err)
	}
	if outErr.Type != output.TypeAuthRequired {
		t.Errorf("type = %q, want %q", outErr.Type, output.TypeAuthRequired)
	}
	if code := output.ExitCodeFor(err); code != output.ExitAuth {
		t.Errorf("exit code = %d, want %d", code, output.ExitAuth)
	}
	assertNoSecrets(t, err.Error(), fakePassword, fakeToken)

	// The JSON error envelope (§6.3) that a --json caller prints must also
	// be free of secrets.
	var buf strings.Builder
	if werr := output.WriteError(&buf, err); werr != nil {
		t.Fatalf("WriteError: %v", werr)
	}
	assertNoSecrets(t, buf.String(), fakePassword, fakeToken)
}

func TestLogoutRemovesCredentialAndIsIdempotent(t *testing.T) {
	resetStoreForTest(t)
	in := &fakeStore{}
	setActiveStore(in)

	if err := StorePassword(SourceDatadis, "usuario@ejemplo.test", fakePassword); err != nil {
		t.Fatalf("StorePassword: %v", err)
	}
	if err := Logout(SourceDatadis); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	st, err := Status(SourceDatadis)
	if err != nil {
		t.Fatalf("Status after logout: %v", err)
	}
	if st.Exists {
		t.Error("credential still present after Logout")
	}
	if err := Logout(SourceDatadis); err != nil {
		t.Fatalf("second Logout should be a no-op, got %v", err)
	}
}

func TestLogoutWhenBackendFails(t *testing.T) {
	resetStoreForTest(t)
	withFakeSecretRegistered(t)
	setActiveStore(&fakeStore{deleteErr: errors.New(authErrDBUS)})

	err := Logout(SourceClientes)
	if err == nil {
		t.Fatal("Logout succeeded although the backend failed")
	}
	var outErr *output.Error
	if !errors.As(err, &outErr) {
		t.Fatalf("Logout error is not typed: %T %v", err, err)
	}
	if outErr.Type != output.TypeAuthRequired {
		t.Errorf("type = %q, want %q", outErr.Type, output.TypeAuthRequired)
	}
	assertNoSecrets(t, err.Error(), fakeToken, fakeCookie)
}

func TestStoreRejectsBadInput(t *testing.T) {
	resetStoreForTest(t)
	setActiveStore(&fakeStore{})

	for _, tc := range []struct {
		name   string
		call   func() error
		wanted string
	}{
		{"unknown source", func() error { return StorePassword("bank", "u", fakePassword) }, "usage"},
		{"empty password", func() error { return StorePassword(SourceDatadis, "u", "") }, "usage"},
		{"session unknown source", func() error { return StoreSession(SourceIDE, "", time.Time{}) }, "usage"},
		{"empty session token", func() error { return StoreSession(SourceDatadis, "", time.Time{}) }, "usage"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call()
			var outErr *output.Error
			if !errors.As(err, &outErr) {
				t.Fatalf("error is not typed: %v", err)
			}
			if tc.wanted != outErr.Type {
				t.Errorf("type = %q, want %q", outErr.Type, tc.wanted)
			}
		})
	}
}

// TestEveryErrorPathCarriesNoSecret walks every exported operation through a
// failing backend whose error text embeds the synthetic secrets, and proves
// that the surfaced error message contains none of them (AGENTS.md §5.1).
func TestEveryErrorPathCarriesNoSecret(t *testing.T) {
	boom := &fakeStore{
		getErr:    errors.New(authErrDBUS),
		setErr:    errors.New(authErrDBUS),
		deleteErr: errors.New(authErrDBUS),
	}
	calls := []struct {
		name string
		run  func() error
	}{
		{"StorePassword", func() error { return StorePassword(SourceDatadis, "u", fakePassword) }},
		{"StoreSession", func() error { return StoreSession(SourceClientes, fakeToken, time.Time{}) }},
		{"Load", func() error { _, err := Load(SourceDatadis); return err }},
		{"Status", func() error { _, err := Status(SourceIDE); return err }},
		{"Logout", func() error { return Logout(SourceClientes) }},
	}
	for _, c := range calls {
		t.Run(c.name, func(t *testing.T) {
			resetStoreForTest(t)
			withFakeSecretRegistered(t)
			setActiveStore(boom)
			err := c.run()
			if err == nil {
				t.Fatal("operation succeeded although the backend failed")
			}
			assertNoSecrets(t, err.Error(), fakeToken, fakePassword, fakeCookie)
		})
	}
}

// TestCredentialStringRedactsProvesNoValueInStructPrinting covers the hard
// rule: no secret can ride out through %v, %s or %#v of the credential or of
// the secret wrapper.
func TestCredentialStringRedactsProvesNoValueInStructPrinting(t *testing.T) {
	resetStoreForTest(t)
	setActiveStore(&fakeStore{})
	_ = StorePassword(SourceDatadis, "usuario@ejemplo.test", fakePassword)
	cred, err := Load(SourceDatadis)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	for _, verb := range []string{"%v", "%+v", "%s", "%#v", "%q"} {
		assertNoSecrets(t, fmt.Sprintf(verb, cred), fakePassword)
		assertNoSecrets(t, fmt.Sprintf(verb, cred.Password), fakePassword)
	}
	if got := cred.String(); got == "" || strings.Contains(got, string(fakePassword[:4])) {
		t.Fatalf("String() leaks or is empty: %q", got)
	}
	if s := cred.String(); !strings.Contains(s, "datadis") {
		t.Errorf("String() loses the safe context fields: %q", s)
	}
}

func TestTokenTooBigIsTypedException(t *testing.T) {
	resetStoreForTest(t)
	withFakeSecretRegistered(t)
	setActiveStore(&fakeStore{getErr: keyringErrDataTooBig, setErr: keyringErrDataTooBig})

	err := StorePassword(SourceDatadis, "u", fakePassword)
	var outErr *output.Error
	if !errors.As(err, &outErr) {
		t.Fatalf("StorePassword error is not typed: %v", err)
	}
	if outErr.Type != output.TypeAuthFailed {
		t.Errorf("type = %q, want %q", outErr.Type, output.TypeAuthFailed)
	}
	assertNoSecrets(t, err.Error(), fakePassword)
}
