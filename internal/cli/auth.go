package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/aam9063/iberdrola-cli/internal/auth"
	"github.com/aam9063/iberdrola-cli/internal/output"
	"github.com/spf13/cobra"
)

// The auth command tree (AUTH-01 part 2, docs/ARRANQUE.md §5.1): login,
// status and logout over internal/auth. The package is thin by contract
// (§8.2): every credential operation is internal/auth's, every stream write
// goes through the runtime (internal/output), every user-facing text is
// Spanish. Command names and flags are English.
//
// Hard rules pinned here (P-06): the password never arrives by flag or pipe
// (usage error, exit 2); the stored value never renders, not even a prefix —
// internal/auth's CredentialStatus carries no value field by construction
// and this layer adds none; a delete without a terminal demands --yes.

// credentialStore is the seam the commands talk to: internal/auth's exported
// API, behind an interface so the tests substitute a fake and never touch a
// real keychain (docs/ARRANQUE.md §9).
type credentialStore interface {
	StorePassword(source, user, password string) error
	StoreSession(source, token string, expiresAt time.Time) error
	Status(source string) (auth.CredentialStatus, error)
	Logout(source string) error
}

// keyringStore adapts internal/auth to the seam. Nothing here reimplements
// the package: every call is a pass-through.
type keyringStore struct{}

func (keyringStore) StorePassword(source, user, password string) error {
	return auth.StorePassword(source, user, password)
}

func (keyringStore) StoreSession(source, token string, expiresAt time.Time) error {
	return auth.StoreSession(source, token, expiresAt)
}

func (keyringStore) Status(source string) (auth.CredentialStatus, error) {
	return auth.Status(source)
}

func (keyringStore) Logout(source string) error { return auth.Logout(source) }

// allSources is the fixed order of the sources, stable across runs and
// renders (datadis first per D-03).
var allSources = [3]string{auth.SourceDatadis, auth.SourceIDE, auth.SourceClientes}

// sourceLabels are the legible Spanish names of the sources.
var sourceLabels = map[string]string{
	auth.SourceDatadis:  "Datadis",
	auth.SourceIDE:      "i-DE",
	auth.SourceClientes: "Iberdrola Clientes",
}

func sourceLabel(source string) string {
	if label, ok := sourceLabels[source]; ok {
		return label
	}
	return source
}

// isKnownSource reports whether the --source value names a source this CLI
// stores credentials for, case-insensitively.
func isKnownSource(value string) bool {
	for _, known := range allSources {
		if strings.EqualFold(value, known) {
			return true
		}
	}
	return false
}

// normalizeSource folds the --source value into the stored constant form.
func normalizeSource(value string) string {
	for _, known := range allSources {
		if strings.EqualFold(value, known) {
			return known
		}
	}
	return value
}

func newUsageError(format string, args ...any) error {
	return output.NewError(output.TypeUsage, fmt.Sprintf(format, args...))
}

func newCancelledError(msg string) error {
	return output.NewError(output.TypeCancelled, msg)
}

// translateAuthError re-keys an error that came from internal/auth (whose
// messages are English internal text, AGENTS.md §6.4) into the Spanish the
// user-facing envelope carries, keyed by taxonomy type — never by message
// text, which no render matches on. source names the source the operation
// acted on; op is "store" or "read".
func translateAuthError(err error, source, op string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, auth.ErrNoCredential) {
		return output.NewError(output.TypeAuthRequired,
			fmt.Sprintf("No hay credenciales guardadas para %s; ejecuta `iberdrola auth login --source %s`.",
				sourceLabel(source), source))
	}
	var typed *output.Error
	if !errors.As(err, &typed) {
		typed = output.NewError(output.TypeInternal, err.Error())
	}
	switch typed.Type {
	case output.TypeUsage:
		// The only usage case that survives internal/auth here is a value
		// too short to be protected (the floor is internal/auth's).
		return output.NewError(output.TypeUsage,
			"Argumento inválido: la credencial es demasiado corta para guardarse en el llavero del sistema.")
	case output.TypeAuthRequired:
		return output.NewError(output.TypeAuthRequired,
			"El llavero del sistema no está disponible en este equipo; prueba más tarde y consulta los detalles con `iberdrola doctor`.")
	case output.TypeAuthFailed:
		return output.NewError(output.TypeAuthFailed,
			"No se pudo guardar la credencial en el llavero del sistema: es demasiado grande.")
	case output.TypeInternal:
		if op == "store" {
			return output.NewError(output.TypeInternal,
				fmt.Sprintf("No se pudo guardar la credencial de %s en el llavero del sistema.", sourceLabel(source)))
		}
		return output.NewError(output.TypeInternal,
			fmt.Sprintf("La credencial guardada para %s no es válida; ejecuta `iberdrola auth login --source %s` de nuevo.",
				sourceLabel(source), source))
	default:
		return err
	}
}

// newAuthCommand builds the auth subtree. Its Run (no subcommand) shows the
// help and returns a usage error: exit 2, like the bare binary.
func newAuthCommand(rt *runContext) *cobra.Command {
	authCmd := &cobra.Command{
		Use:   "auth",
		Short: "Gestiona las credenciales del llavero del sistema",
		Long: `Gestiona las credenciales del llavero del sistema para las fuentes datadis, ide y clientes.

Las contraseñas y los tokens nunca se muestran, ni siquiera un prefijo: solo si existen, de qué tipo son, cuándo se guardaron y si parecen caducadas.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return helpAndUsageError(cmd)
		},
	}

	login := &cobra.Command{
		Use:   "login --source {datadis|ide|clientes}",
		Short: "Guarda la credencial de una fuente en el llavero",
		Long: `Guarda en el llavero del sistema la credencial de una fuente.

Para datadis e ide pide el nombre de usuario y la contraseña de forma interactiva; la contraseña se lee sin mostrarla en pantalla y NO se acepta por flag ni por tubería. Para clientes guarda el token o cookie de sesión que la app entrega, leído igualmente sin eco.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return rt.runLogin(cmd)
		},
	}
	login.Flags().String("source", "", "fuente a la que pertenece la credencial: datadis, ide o clientes")

	status := &cobra.Command{
		Use:   "status [--source {datadis|ide|clientes}]",
		Short: "Muestra qué credenciales hay guardadas, sin revelar los valores",
		RunE: func(cmd *cobra.Command, args []string) error {
			return rt.runStatus(cmd)
		},
	}
	status.Flags().String("source", "", "muestra solo esta fuente: datadis, ide o clientes")

	logout := &cobra.Command{
		Use:   "logout [--source {datadis|ide|clientes} | --all] [--yes]",
		Short: "Borra del llavero la credencial de una fuente, o todas",
		Long: `Borra del llavero del sistema la credencial de una fuente (--source), o toda la credencial local de las tres fuentes (--all).

Es una acción local destructiva: dentro de una terminal pide confirmación; sin terminal exige --yes.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return rt.runLogout(cmd)
		},
	}
	logout.Flags().String("source", "", "borra solo esta fuente: datadis, ide o clientes")
	logout.Flags().Bool("all", false, "borra toda la credencial local (las tres fuentes)")
	logout.Flags().Bool("yes", false, "no pide confirmación (para ejecuciones sin terminal)")

	authCmd.AddCommand(login, status, logout)
	return authCmd
}

// helpAndUsageError prints the command's help on stdout and returns a usage
// error (exit 2): a bare group without a subcommand is a CLI mistake.
func helpAndUsageError(cmd *cobra.Command) error {
	_ = cmd.Help()
	return newUsageError("Se esperaba un subcomando: %s --help muestra la ayuda disponible.", cmd.CommandPath())
}

// loginSourceFlag validates the --source flag of login and status.
func sourceFlag(cmd *cobra.Command) (string, error) {
	value, err := cmd.Flags().GetString("source")
	if err != nil {
		return "", err
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return "", newUsageError("Falta --source: usa una de datadis, ide o clientes.")
	}
	if !isKnownSource(value) {
		return "", newUsageError("Fuente desconocida: %q. Las fuentes válidas son datadis, ide y clientes.", value)
	}
	return normalizeSource(value), nil
}

// requireTerminal refuses interactive input when stdin is not a terminal: a
// password read from a pipe or a file would leak into process listings,
// logs and command history (P-06).
func (rt *runContext) requireTerminal() error {
	if !rt.prompter.Interactive() {
		return newUsageError("La contraseña se lee solo de forma interactiva: ejecuta `iberdrola auth login --source <fuente>` dentro de una terminal, no por tubería ni por fichero.")
	}
	return nil
}

// runLogin stores one credential. The password path never touches a flag,
// never echoes and never logs: the value goes straight from the prompter
// into internal/auth.
func (rt *runContext) runLogin(cmd *cobra.Command) error {
	source, err := sourceFlag(cmd)
	if err != nil {
		return err
	}
	label := sourceLabel(source)

	if err := rt.requireTerminal(); err != nil {
		return err
	}

	if source == auth.SourceClientes {
		token, err := rt.prompter.Secret(fmt.Sprintf("Token o cookie de sesión de %s (no se verá al escribir): ", label))
		if err != nil {
			return rt.readFailure(err)
		}
		token = strings.TrimSpace(token)
		if token == "" {
			return newUsageError("El token de sesión no puede estar vacío.")
		}
		if err := rt.store.StoreSession(source, token, time.Time{}); err != nil {
			return translateAuthError(err, source, "store")
		}
		rt.writeStdout(rt.credentialStoredNotice(source))
		return nil
	}

	user, err := rt.prompter.Line(fmt.Sprintf("Usuario de %s: ", label))
	if err != nil {
		return rt.readFailure(err)
	}
	user = strings.TrimSpace(user)
	if user == "" {
		return newUsageError("El nombre de usuario no puede estar vacío.")
	}
	password, err := rt.prompter.Secret(fmt.Sprintf("Contraseña de %s (no se verá al escribir): ", label))
	if err != nil {
		return rt.readFailure(err)
	}
	password = strings.TrimSpace(password)
	if password == "" {
		return newUsageError("La contraseña no puede estar vacía.")
	}
	if err := rt.store.StorePassword(source, user, password); err != nil {
		return translateAuthError(err, source, "store")
	}
	rt.writeStdout(rt.credentialStoredNotice(source))
	return nil
}

// readFailure maps an interactive-read failure (terminal closed, EOF) to a
// clean typed error; nothing stored, nothing printed beyond the envelope.
func (rt *runContext) readFailure(err error) error {
	if err == nil {
		return newUsageError("La entrada interactiva se cerró antes de leer el dato pedido.")
	}
	// Ctrl-D at a prompt is the user asking to stop, not a broken machine:
	// exit 2 (cancelled) tells the truth; exit 1 (internal) would blame the CLI
	// for something the person did.
	if errors.Is(err, io.EOF) {
		return output.NewError(output.TypeCancelled, "Entrada cancelada: no se leyó ningún dato.")
	}
	return output.NewError(output.TypeInternal, "No se pudo leer la entrada del terminal: "+err.Error())
}

// credentialStoredNotice is the legible confirmation of a stored credential.
// It names the source and the keyring, never the value and never the account
// name (P-06, P-07).
func (rt *runContext) credentialStoredNotice(source string) string {
	msg := fmt.Sprintf("Credencial de %s guardada en el llavero del sistema.", sourceLabel(source))
	if !rt.utf8 {
		msg = toASCII(msg)
	}
	var b strings.Builder
	for _, line := range wrap(msg, rt.width) {
		b.WriteString(line + "\n")
	}
	for _, line := range wrap(notice(rt.utf8), rt.width) {
		b.WriteString(rt.muted(line) + "\n")
	}
	return b.String()
}

// muted paints a line dim (and flattens it for non-UTF-8 terminals).
func (rt *runContext) muted(text string) string {
	if !rt.utf8 {
		text = toASCII(text)
	}
	return rt.palette.Muted(text)
}

// runStatus renders the per-source credential status: existence, kind, when
// it was stored and whether it looks expired — never the value (P-06).
func (rt *runContext) runStatus(cmd *cobra.Command) error {
	source, err := cmd.Flags().GetString("source")
	if err != nil {
		return err
	}
	source = strings.TrimSpace(source)
	var wanted []string
	if source == "" {
		wanted = allSources[:]
	} else {
		if !isKnownSource(source) {
			return newUsageError("Fuente desconocida: %q. Las fuentes válidas son datadis, ide y clientes.", source)
		}
		wanted = []string{normalizeSource(source)}
	}

	statuses := make([]auth.CredentialStatus, 0, len(wanted))
	for _, wantedSource := range wanted {
		st, err := rt.store.Status(wantedSource)
		if err != nil {
			return translateAuthError(err, wantedSource, "read")
		}
		statuses = append(statuses, st)
	}

	rendered, err := renderAuthStatus(statuses, rt.renderWidth(), *rt.palette, rt.utf8)
	if err != nil {
		return output.NewError(output.TypeInternal, "No se pudo renderizar el estado de las credenciales: "+err.Error())
	}
	rt.writeStdout(rendered)
	return nil
}

// runLogout deletes one source's credential or the whole local set. Without
// a terminal it demands --yes and answers confirmation_required (exit 2);
// inside a terminal it asks, and a refusal is cancelled (exit 2), not a
// silent no-op.
func (rt *runContext) runLogout(cmd *cobra.Command) error {
	sourceValue, err := cmd.Flags().GetString("source")
	if err != nil {
		return err
	}
	sourceValue = strings.TrimSpace(sourceValue)
	all, err := cmd.Flags().GetBool("all")
	if err != nil {
		return err
	}
	yes, err := cmd.Flags().GetBool("yes")
	if err != nil {
		return err
	}

	if sourceValue == "" && !all {
		return newUsageError("Indica --source datadis|ide|clientes o --all: este comando borra credenciales y no se ejecuta a ciegas.")
	}
	if sourceValue != "" && all {
		return newUsageError("Usa --source o --all, no las dos.")
	}

	var targets []string
	if all {
		targets = allSources[:]
	} else {
		if !isKnownSource(sourceValue) {
			return newUsageError("Fuente desconocida: %q. Las fuentes válidas son datadis, ide y clientes.", sourceValue)
		}
		targets = []string{normalizeSource(sourceValue)}
	}

	if !yes {
		if !rt.prompter.Interactive() {
			return output.NewError(output.TypeConfirmationRequired,
				"El borrado pide confirmación: ejecuta el comando dentro de una terminal, o añade --yes.")
		}
		answer, err := rt.prompter.Line(deletionPrompt(targets))
		if err != nil {
			return newCancelledError("Operación cancelada; no se ha borrado nada.")
		}
		if !confirmative(answer) {
			return newCancelledError("Operación cancelada; no se ha borrado nada.")
		}
	}

	var notes []string
	for _, target := range targets {
		// A corrupt stored blob must not block the delete: the end state the
		// caller asked for (nothing stored) is what matters.
		st, stErr := rt.store.Status(target)
		if stErr != nil {
			st = auth.CredentialStatus{Source: target}
		}
		if err := rt.store.Logout(target); err != nil {
			return translateAuthError(err, target, "delete")
		}
		if st.Exists {
			notes = append(notes, fmt.Sprintf("Credencial de %s borrada del llavero del sistema.", sourceLabel(target)))
		} else {
			notes = append(notes, fmt.Sprintf("No había credencial guardada para %s: nada que borrar.", sourceLabel(target)))
		}
	}
	rt.writeStdout(rt.renderLogoutNotes(notes))
	return nil
}

// deletionPrompt announces what will be deleted. For --all it names the
// whole local credential set, as the spec asks.
func deletionPrompt(targets []string) string {
	labels := make([]string, 0, len(targets))
	for _, t := range targets {
		labels = append(labels, sourceLabel(t))
	}
	if len(targets) > 1 {
		return fmt.Sprintf("Se van a borrar del llavero TODAS las credenciales locales (%s). ¿Confirmar? (s/N): ",
			strings.Join(labels, ", "))
	}
	return fmt.Sprintf("Se va a borrar del llavero la credencial de %s. ¿Confirmar? (s/N): ", labels[0])
}

// confirmative accepts the affirmatives a Spanish and English speaker types.
func confirmative(answer string) bool {
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "s", "si", "sí", "y", "yes":
		return true
	default:
		return false
	}
}

// renderLogoutNotes assembles the per-source deletion notes with the
// non-affiliation notice closing the render.
func (rt *runContext) renderLogoutNotes(notes []string) string {
	var b strings.Builder
	for _, note := range notes {
		for _, line := range wrap(note, rt.width) {
			b.WriteString(rt.muted(line) + "\n")
		}
	}
	for _, line := range wrap(notice(rt.utf8), rt.width) {
		b.WriteString(rt.muted(line) + "\n")
	}
	return b.String()
}
