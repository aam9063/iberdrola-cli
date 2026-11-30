package cli

import (
	"io"
	"strings"
	"testing"

	"github.com/aam9063/iberdrola-cli/internal/output"
	"github.com/charmbracelet/x/ansi"
)

// Tests added by the review of AUTH-01 part 2. Each one pins a gap the
// reviewer reproduced against the first version of the command layer.

// TestLogoutYesWithoutTerminalDeletes covers the sanctioned scripted path: the
// message tells the user to add --yes, so --yes has to work and has to delete
// exactly one source without asking anything.
func TestLogoutYesWithoutTerminalDeletes(t *testing.T) {
	store := statusFixture()
	rt, out, errOut := newTestContext(store, &fakePrompter{interactive: false})

	if code := runCLI(rt, "auth", "logout", "--source", "datadis", "--yes"); code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut.String())
	}
	if len(store.logoutCalls) != 1 || store.logoutCalls[0] != "datadis" {
		t.Fatalf("exactly datadis must be deleted, got %+v", store.logoutCalls)
	}
	if !strings.Contains(out.String(), "Datadis") {
		t.Errorf("the note must name the source:\n%s", out.String())
	}
}

// TestLogoutAllYesDeletesEverySource pins --all: three sources in, three
// deletions out, no confirmation, no prompt.
func TestLogoutAllYesDeletesEverySource(t *testing.T) {
	store := statusFixture()
	rt, _, errOut := newTestContext(store, &fakePrompter{interactive: false})

	if code := runCLI(rt, "auth", "logout", "--all", "--yes"); code != 0 {
		t.Fatalf("exit %d, stderr:\n%s", code, errOut.String())
	}
	if len(store.logoutCalls) != 3 {
		t.Fatalf("--all must delete every source, got %+v", store.logoutCalls)
	}
}

// TestPromptEOFIsCancelledNotInternal pins the typing of Ctrl-D: a person
// stopping a prompt is "cancelled" (exit 2), not an internal failure (exit 1),
// which would blame the CLI for something the person did.
func TestPromptEOFIsCancelledNotInternal(t *testing.T) {
	rt, _, _ := newTestContext(newFakeStore(), &fakePrompter{interactive: true})

	err := rt.readFailure(io.EOF)
	if err == nil {
		t.Fatal("want an error")
	}
	if code := output.ExitCodeFor(err); code != output.ExitUsage {
		t.Errorf("exit code = %d, want %d (cancelled)", code, output.ExitUsage)
	}
	if !strings.Contains(err.Error(), "cancelada") {
		t.Errorf("the message must say it was cancelled, got %q", err.Error())
	}
}

// TestNoticesRespectTheWidth pins the rule the reviewer found broken in the
// confirmation and logout writers: no line may exceed the terminal width
// between 40 and 140 cells. Those two lines used to be written raw.
func TestNoticesRespectTheWidth(t *testing.T) {
	for _, width := range []int{40, 50, 60, 80, 100, 140} {
		rt, _, _ := newTestContext(newFakeStore(), &fakePrompter{})
		rt.width = width

		renders := map[string]string{
			"stored notice": rt.credentialStoredNotice("datadis"),
			"logout notes":  rt.renderLogoutNotes([]string{"Credencial de Iberdrola Clientes borrada del llavero del sistema."}),
		}
		for name, text := range renders {
			for _, line := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
				if w := ansi.StringWidth(line); w > width {
					t.Errorf("%s at %d columns: line of %d cells: %q", name, width, w, line)
				}
			}
		}
	}
}

// TestASCIITerminalGetsOnlyASCII pins the §5.1 rule for the status render: the
// ASCII goldens used to pin "sí", "contraseña" and "sesión" verbatim, which is
// mojibake on an ISO-8859-1 terminal and a broken contract.
func TestASCIITerminalGetsOnlyASCII(t *testing.T) {
	for _, width := range []int{60, 100} {
		got, err := renderAuthStatus(authFixtureStored, width, Palette{Color: false}, false)
		if err != nil {
			t.Fatalf("width %d: %v", width, err)
		}
		for _, line := range strings.Split(got, "\n") {
			for _, r := range line {
				if r > 127 {
					t.Errorf("width %d: non-ASCII rune %q in an ASCII render: %q", width, r, line)
				}
			}
		}
	}
}
