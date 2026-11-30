package cli

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/iberdrola-cli/internal/auth"
	"github.com/aam9063/iberdrola-cli/internal/output"
)

// The doubles of the command layer (AGENTS.md 5.1): a credential store and a
// prompter seam. No test here ever touches the OS keychain or a terminal;
// internal/auth owns its own seam, and the commands receive theirs injected.

type passwordCall struct{ source, user, password string }

type fakeStore struct {
	statuses     map[string]auth.CredentialStatus
	statusErrors map[string]error
	storeErrors  map[string]error
	logoutErrors map[string]error

	passwordCalls []passwordCall
	sessionCalls  []passwordCall
	logoutCalls   []string
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		statuses:     map[string]auth.CredentialStatus{},
		statusErrors: map[string]error{},
		storeErrors:  map[string]error{},
		logoutErrors: map[string]error{},
	}
}

func (f *fakeStore) StorePassword(source, user, password string) error {
	f.passwordCalls = append(f.passwordCalls, passwordCall{source, user, password})
	if err := f.storeErrors["store:"+source]; err != nil {
		return err
	}
	f.statuses[source] = auth.CredentialStatus{
		Source: source, Exists: true, Kind: auth.KindPassword,
		StoredAt: time.Date(2026, 11, 28, 17, 40, 0, 0, Madrid()),
	}
	return nil
}

func (f *fakeStore) StoreSession(source, token string, expiresAt time.Time) error {
	f.sessionCalls = append(f.sessionCalls, passwordCall{source, "", token})
	if err := f.storeErrors["store:"+source]; err != nil {
		return err
	}
	f.statuses[source] = auth.CredentialStatus{
		Source: source, Exists: true, Kind: auth.KindSession,
		StoredAt: time.Date(2026, 11, 28, 17, 40, 0, 0, Madrid()),
		Expires:  !expiresAt.IsZero(),
	}
	return nil
}

func (f *fakeStore) Status(source string) (auth.CredentialStatus, error) {
	if err := f.statusErrors[source]; err != nil {
		return auth.CredentialStatus{}, err
	}
	if st, ok := f.statuses[source]; ok {
		return st, nil
	}
	return auth.CredentialStatus{Source: source}, nil
}

func (f *fakeStore) Logout(source string) error {
	f.logoutCalls = append(f.logoutCalls, source)
	if err := f.logoutErrors[source]; err != nil {
		return err
	}
	delete(f.statuses, source)
	return nil
}

// fakePrompter answers Line and Secret calls from a scripted queue.
type fakePrompter struct {
	interactive bool
	lines       []string
	secrets     []string
	prompts     []string
}

func (f *fakePrompter) Interactive() bool { return f.interactive }

func (f *fakePrompter) Line(prompt string) (string, error) {
	f.prompts = append(f.prompts, prompt)
	if len(f.lines) == 0 {
		return "", nil
	}
	answer := f.lines[0]
	f.lines = f.lines[1:]
	return answer, nil
}

func (f *fakePrompter) Secret(prompt string) (string, error) {
	f.prompts = append(f.prompts, prompt)
	if len(f.secrets) == 0 {
		return "", nil
	}
	answer := f.secrets[0]
	f.secrets = f.secrets[1:]
	return answer, nil
}

func newTestContext(store *fakeStore, prompter *fakePrompter) (*runContext, *strings.Builder, *strings.Builder) {
	rt := &runContext{
		store:    store,
		prompter: prompter,
		palette:  &Palette{Color: false},
		utf8:     true,
		width:    100,
	}
	var out, errOut strings.Builder
	rt.out = &out
	rt.errW = &errOut
	return rt, &out, &errOut
}

// runCLI runs args through the production execute path and returns the exit
// code; the envelope, if any, is already on errOut.
func runCLI(rt *runContext, args ...string) int {
	return executeRoot(rt, args)
}

// envelopeOf parses the single JSON error envelope written to errOut.
func envelopeOf(t *testing.T, raw string) (typ, message string, exitCode int) {
	t.Helper()
	raw = strings.TrimSpace(raw)
	if raw == "" {
		t.Fatal("no error envelope on stderr")
	}
	var env struct {
		Error struct {
			Type     string `json:"type"`
			Message  string `json:"message"`
			ExitCode int    `json:"exit_code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		t.Fatalf("stderr is not one JSON envelope: %v\n%s", err, raw)
	}
	if strings.Count(strings.TrimSuffix(raw, "\n"), "\n") != 0 {
		t.Errorf("the envelope must be a single line, got:\n%s", raw)
	}
	return env.Error.Type, env.Error.Message, env.Error.ExitCode
}

func assertUsageError(t *testing.T, code int, errOut string) {
	t.Helper()
	typ, msg, exit := envelopeOf(t, errOut)
	if typ != output.TypeUsage {
		t.Errorf("expected a usage error, got %q: %s", typ, msg)
	}
	if exit != int(output.ExitUsage) || code != int(output.ExitUsage) {
		t.Errorf("usage errors exit 2, got exit_code=%d, process=%d", exit, code)
	}
}

// --- login ---

func TestLoginStoresPasswordAndNeverPrintsIt(t *testing.T) {
	store := newFakeStore()
	prompter := &fakePrompter{interactive: true, lines: []string{"miguel@correo.es"}, secrets: []string{"s3cr3t-passw0rd"}}
	rt, out, errOut := newTestContext(store, prompter)

	code := runCLI(rt, "auth", "login", "--source", "datadis")
	if code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut.String())
	}
	if len(store.passwordCalls) != 1 || store.sessionCalls != nil {
		t.Fatalf("expected one StorePassword call, got %+v", store.passwordCalls)
	}
	if call := store.passwordCalls[0]; call.source != auth.SourceDatadis ||
		call.user != "miguel@correo.es" || call.password != "s3cr3t-passw0rd" {
		t.Errorf("wrong stored credential: source=%q user=%q password=%q", call.source, call.user, call.password)
	}
	// P-06: the password (and the account name) never leaves the process.
	for stream, text := range map[string]string{"stdout": out.String(), "stderr": errOut.String()} {
		if strings.Contains(text, "s3cr3t-passw0rd") || strings.Contains(text, "miguel@correo.es") {
			t.Errorf("the %s stream carries the secret or the account name:\n%s", stream, text)
		}
	}
	if got := out.String(); !strings.Contains(got, "Datadis") || !strings.Contains(got, "llavero") {
		t.Errorf("the confirmation must name the source and the keyring:\n%s", got)
	}
	// The prompt for the account name is visible; the password prompt is not
	// echoed, but its prompt line must still have been printed.
	if len(prompter.prompts) < 2 {
		t.Errorf("the user and the password prompts must be shown, got %+v", prompter.prompts)
	}
}

func TestLoginRequiresATerminal(t *testing.T) {
	store := newFakeStore()
	prompter := &fakePrompter{interactive: false}
	rt, _, errOut := newTestContext(store, prompter)

	code := runCLI(rt, "auth", "login", "--source", "ide")
	assertUsageError(t, code, errOut.String())
	if _, msg, _ := envelopeOf(t, errOut.String()); !strings.Contains(msg, "terminal") {
		t.Errorf("the message must send the user to a terminal: %s", msg)
	}
	if store.passwordCalls != nil || store.sessionCalls != nil {
		t.Errorf("nothing may be stored without a terminal: %+v", store.passwordCalls)
	}
	if len(prompter.prompts) != 0 {
		t.Errorf("no prompt may run without a terminal: %+v", prompter.prompts)
	}
}

func TestLoginRejectsAPasswordFlag(t *testing.T) {
	store := newFakeStore()
	rt, _, errOut := newTestContext(store, &fakePrompter{interactive: true, secrets: []string{"x"}})

	code := runCLI(rt, "auth", "login", "--source", "datadis", "--password", "never")
	assertUsageError(t, code, errOut.String())
	if store.passwordCalls != nil {
		t.Errorf("a password must never arrive by flag: %+v", store.passwordCalls)
	}
}

func TestLoginRejectsUnknownSource(t *testing.T) {
	store := newFakeStore()
	rt, _, errOut := newTestContext(store, &fakePrompter{interactive: true})

	code := runCLI(rt, "auth", "login", "--source", "gasnaturalfenosa")
	assertUsageError(t, code, errOut.String())
	if _, msg, _ := envelopeOf(t, errOut.String()); !strings.Contains(msg, "datadis") {
		t.Errorf("the message must name the valid sources: %s", msg)
	}
	if store.passwordCalls != nil {
		t.Errorf("nothing may be stored for an unknown source: %+v", store.passwordCalls)
	}
}

func TestLoginRejectsEmptyInputs(t *testing.T) {
	cases := []struct {
		name     string
		lines    []string
		secrets  []string
		storeErr bool
	}{
		{"empty user", []string{""}, []string{"s3cr3t-passw0rd"}, false},
		{"empty password", []string{"miguel@correo.es"}, []string{""}, false},
		{"store rejects a short value", []string{"miguel@correo.es"}, []string{"ok-pass"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := newFakeStore()
			if tc.storeErr {
				store.storeErrors["store:datadis"] = output.NewError(output.TypeUsage, "auth: the datadis credential is too short: at least 4 characters are required")
			}
			rt, _, errOut := newTestContext(store, &fakePrompter{interactive: true, lines: tc.lines, secrets: tc.secrets})

			code := runCLI(rt, "auth", "login", "--source", "datadis")
			assertUsageError(t, code, errOut.String())
		})
	}
}

func TestLoginClientesStoresASessionToken(t *testing.T) {
	store := newFakeStore()
	prompter := &fakePrompter{interactive: true, secrets: []string{"app-cookie-value-123"}}
	rt, _, errOut := newTestContext(store, prompter)

	code := runCLI(rt, "auth", "login", "--source", "clientes")
	if code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut.String())
	}
	if len(store.sessionCalls) != 1 || store.passwordCalls != nil {
		t.Fatalf("clientes stores a session, got %+v / %+v", store.sessionCalls, store.passwordCalls)
	}
	if call := store.sessionCalls[0]; call.source != auth.SourceClientes || call.password != "app-cookie-value-123" {
		t.Errorf("wrong session: source=%q token=%q", call.source, call.password)
	}
	if len(store.sessionCalls) == 1 && store.sessionCalls[0].user != "" {
		t.Errorf("a session credential carries no account name")
	}
}

// --- status ---

func statusFixture() *fakeStore {
	store := newFakeStore()
	store.statuses[auth.SourceDatadis] = auth.CredentialStatus{
		Source: auth.SourceDatadis, Exists: true, Kind: auth.KindPassword,
		StoredAt: time.Date(2026, 11, 28, 17, 40, 0, 0, Madrid()),
	}
	store.statuses[auth.SourceIDE] = auth.CredentialStatus{
		Source: auth.SourceIDE, Exists: true, Kind: auth.KindSession,
		StoredAt: time.Date(2026, 11, 20, 9, 15, 0, 0, Madrid()),
	}
	store.statuses[auth.SourceClientes] = auth.CredentialStatus{
		Source: auth.SourceClientes, Exists: true, Kind: auth.KindSession,
		StoredAt: time.Date(2026, 11, 10, 13, 22, 0, 0, Madrid()), Expires: true,
	}
	return store
}

func TestStatusShowsPresenceNeverValues(t *testing.T) {
	store := statusFixture()
	rt, out, errOut := newTestContext(store, &fakePrompter{})

	code := runCLI(rt, "auth", "status")
	if code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut.String())
	}
	got := out.String()
	for _, want := range []string{"Datadis", "i-DE", "Clientes", "contraseña", "sesión", "28 nov, 17:40", "20 nov, 09:15"} {
		if !strings.Contains(got, want) {
			t.Errorf("the status output lost %q:\n%s", want, got)
		}
	}
	// Not the value, not even a prefix: the fixture names are the canaries a
	// leak would carry.
	for _, secret := range []string{"s3cr3t", "sess-token", "app-cookie"} {
		if strings.Contains(got, secret) {
			t.Errorf("the status output carries a secret-shaped fragment %q:\n%s", secret, got)
		}
	}
	if !strings.Contains(got, "no afiliado") {
		t.Errorf("the render must close with the non-affiliation notice:\n%s", got)
	}
}

func TestStatusSingleSourceAndUnknownSource(t *testing.T) {
	store := statusFixture()
	rt, out, errOut := newTestContext(store, &fakePrompter{})
	if code := runCLI(rt, "auth", "status", "--source", "ide"); code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut.String())
	}
	if got := out.String(); !strings.Contains(got, "i-DE") || strings.Contains(got, "28 nov, 17:40") || strings.Contains(got, "10 nov, 13:22") {
		t.Errorf("--source ide must render only ide:\n%s", got)
	}

	rt2, _, errOut2 := newTestContext(statusFixture(), &fakePrompter{})
	code := runCLI(rt2, "auth", "status", "--source", "iberdrola")
	assertUsageError(t, code, errOut2.String())
}

func TestStatusKeyringUnavailableIsAuthRequired(t *testing.T) {
	store := newFakeStore()
	store.statusErrors[auth.SourceDatadis] = output.NewError(output.TypeAuthRequired,
		"auth: the system keyring is not available (get the datadis credential: unavailable)")
	rt, _, errOut := newTestContext(store, &fakePrompter{})

	code := runCLI(rt, "auth", "status")
	typ, msg, exit := envelopeOf(t, errOut.String())
	if code != int(output.ExitAuth) || exit != int(output.ExitAuth) || typ != output.TypeAuthRequired {
		t.Fatalf("expected auth_required exit 3, got type=%q exit=%d/%d", typ, exit, code)
	}
	if !strings.Contains(msg, "llavero") {
		t.Errorf("the Spanish message must name the keyring: %s", msg)
	}
}

func TestStatusCorruptCredentialIsInternal(t *testing.T) {
	store := newFakeStore()
	store.statusErrors[auth.SourceIDE] = output.NewError(output.TypeInternal,
		"auth: the stored ide credential is corrupt; run iberdrola login again")
	rt, _, errOut := newTestContext(store, &fakePrompter{})

	code := runCLI(rt, "auth", "status")
	typ, msg, exit := envelopeOf(t, errOut.String())
	if code != int(output.ExitInternal) || exit != int(output.ExitInternal) || typ != output.TypeInternal {
		t.Fatalf("expected internal exit 1, got type=%q exit=%d/%d", typ, exit, code)
	}
	// The message is Spanish and tells the user how to fix it.
	if !strings.Contains(msg, "auth login") {
		t.Errorf("the message must say how to recover: %s", msg)
	}
}

// --- logout ---

func TestLogoutNeedsConfirmationWithoutATerminal(t *testing.T) {
	store := statusFixture()
	rt, _, errOut := newTestContext(store, &fakePrompter{interactive: false})

	code := runCLI(rt, "auth", "logout", "--source", "datadis")
	typ, msg, exit := envelopeOf(t, errOut.String())
	if typ != output.TypeConfirmationRequired || exit != int(output.ExitUsage) || code != int(output.ExitUsage) {
		t.Fatalf("expected confirmation_required exit 2, got type=%q exit=%d/%d", typ, exit, code)
	}
	if !strings.Contains(msg, "--yes") {
		t.Errorf("the message must name --yes: %s", msg)
	}
	if store.logoutCalls != nil {
		t.Errorf("nothing may be deleted without confirmation: %+v", store.logoutCalls)
	}
}

func TestLogoutConfirmsOnATerminalAndDeletes(t *testing.T) {
	store := statusFixture()
	prompter := &fakePrompter{interactive: true, lines: []string{"s"}}
	rt, out, errOut := newTestContext(store, prompter)

	code := runCLI(rt, "auth", "logout", "--source", "datadis")
	if code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut.String())
	}
	if len(store.logoutCalls) != 1 || store.logoutCalls[0] != auth.SourceDatadis {
		t.Errorf("only datadis may be deleted: %+v", store.logoutCalls)
	}
	if got := out.String(); !strings.Contains(got, "Datadis") {
		t.Errorf("the confirmation render must name the source:\n%s", got)
	}
}

func TestLogoutCancelledDeletesNothing(t *testing.T) {
	store := statusFixture()
	rt, _, errOut := newTestContext(store, &fakePrompter{interactive: true, lines: []string{"n"}})

	code := runCLI(rt, "auth", "logout", "--source", "datadis")
	typ, msg, exit := envelopeOf(t, errOut.String())
	if typ != output.TypeCancelled || code != int(output.ExitUsage) || exit != int(output.ExitUsage) {
		t.Fatalf("expected cancelled exit 2, got type=%q exit=%d/%d", typ, exit, code)
	}
	if store.logoutCalls != nil {
		t.Errorf("a cancellation must delete nothing: %+v", store.logoutCalls)
	}
	if !strings.Contains(msg, "cancelada") {
		t.Errorf("the message must say the operation was cancelled: %s", msg)
	}
}

func TestLogoutAllConfirmsAndDeletesEverySource(t *testing.T) {
	store := statusFixture()
	prompter := &fakePrompter{interactive: true, lines: []string{"s"}}
	rt, out, errOut := newTestContext(store, prompter)

	code := runCLI(rt, "auth", "logout", "--all")
	if code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut.String())
	}
	if len(store.logoutCalls) != 3 {
		t.Errorf("--all deletes the three sources: %+v", store.logoutCalls)
	}
	if got := out.String(); !strings.Contains(got, "Datadis") || !strings.Contains(got, "i-DE") || !strings.Contains(got, "Clientes") {
		t.Errorf("the render must report each source:\n%s", got)
	}
	// --all says so in the prompt: it names the whole local credential set.
	if len(prompter.prompts) != 1 || !strings.Contains(prompter.prompts[0], "TODAS") {
		t.Errorf("--all must announce it deletes every source: %+v", prompter.prompts)
	}
}

func TestLogoutMissingCredentialStillSucceeds(t *testing.T) {
	store := newFakeStore() // nothing stored anywhere
	rt, out, errOut := newTestContext(store, &fakePrompter{interactive: true, lines: []string{"s"}})

	code := runCLI(rt, "auth", "logout", "--source", "ide")
	if code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut.String())
	}
	if len(store.logoutCalls) != 1 {
		t.Errorf("logout proceeds even without a stored credential: %+v", store.logoutCalls)
	}
	if got := out.String(); !strings.Contains(got, "ide") && !strings.Contains(got, "i-DE") {
		t.Errorf("the render must name the source:\n%s", got)
	}
}

func TestLogoutDeletesEvenWhenStatusFails(t *testing.T) {
	store := newFakeStore()
	store.statusErrors[auth.SourceDatadis] = output.NewError(output.TypeInternal, "auth: the stored datadis credential is corrupt; run iberdrola login again")
	rt, _, errOut := newTestContext(store, &fakePrompter{interactive: true, lines: []string{"s"}})

	code := runCLI(rt, "auth", "logout", "--source", "datadis")
	if code != 0 {
		t.Fatalf("a corrupt blob must not block the delete, exit %d, stderr:\n%s", code, errOut.String())
	}
	if len(store.logoutCalls) != 1 {
		t.Errorf("the credential must still be deleted: %+v", store.logoutCalls)
	}
}

func TestLogoutBadFlags(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"no source and no all", []string{"auth", "logout"}},
		{"both source and all", []string{"auth", "logout", "--source", "datadis", "--all"}},
		{"unknown source", []string{"auth", "logout", "--source", "gasnaturalfenosa"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := statusFixture()
			rt, _, errOut := newTestContext(store, &fakePrompter{interactive: true, lines: []string{"s"}})
			code := runCLI(rt, tc.args...)
			assertUsageError(t, code, errOut.String())
			if store.logoutCalls != nil {
				t.Errorf("bad flags must delete nothing: %+v", store.logoutCalls)
			}
		})
	}
}

// --- command surface ---

func TestNoArgsShowsHelpAndExits2(t *testing.T) {
	rt, out, errOut := newTestContext(newFakeStore(), &fakePrompter{})
	code := runCLI(rt)
	if code != int(output.ExitUsage) {
		t.Fatalf("the bare binary exits 2 until the TUI exists, got %d", code)
	}
	if got := out.String(); !strings.Contains(got, "Comandos disponibles") || !strings.Contains(got, "auth") || !strings.Contains(got, "llavero") {
		t.Errorf("the help must list the command tree:\n%s", got)
	}
	assertUsageError(t, code, errOut.String())
}

func TestHelpFlagExitsZero(t *testing.T) {
	rt, out, errOut := newTestContext(newFakeStore(), &fakePrompter{})
	code := runCLI(rt, "--help")
	if code != 0 {
		t.Fatalf("--help exits 0, got %d, stderr:\n%s", code, errOut.String())
	}
	if got := out.String(); !strings.Contains(got, "Uso") || !strings.Contains(got, "auth") {
		t.Errorf("--help must show usage on stdout in Spanish:\n%s", got)
	}
	if errOut.Len() != 0 {
		t.Errorf("--help must write nothing to stderr:\n%s", errOut.String())
	}
}

func TestNoColorFlagSuppressesSGR(t *testing.T) {
	store := statusFixture()
	rt, out, _ := newTestContext(store, &fakePrompter{})
	rt.palette = &Palette{Color: true}

	code := runCLI(rt, "auth", "status", "--no-color")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if strings.Contains(out.String(), "\x1b[") {
		t.Errorf("--no-color must suppress every SGR sequence:\n%s", out.String())
	}
}
