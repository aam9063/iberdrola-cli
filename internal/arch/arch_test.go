package arch

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// testModule is the module path of this repository; the fixture trees under
// testdata/arch/ import module-internal packages under it with the real
// module path, so the internal-package rules behave exactly as they do on
// the real tree.
const testModule = "github.com/aam9063/iberdrola-cli"

// repoRoot walks up from this package directory until it finds go.mod.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("cannot get wd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found from internal/arch upward")
		}
		dir = parent
	}
}

// scanFixtures scans the named fixture tree under testdata/arch/. The tests
// pass the real module path: the fixtures import internal packages exactly
// as production code would.
func scanFixtures(t *testing.T, rel string) []Finding {
	t.Helper()
	findings, err := ScanTree(filepath.Join(repoRoot(t), "testdata", "arch", rel), testModule)
	if err != nil {
		t.Fatalf("ScanTree(%s): %v", rel, err)
	}
	return findings
}

// assertFindings compares the findings against the expected set, ignoring
// line numbers (the messages pin the behaviour; the lines would only make
// every fixture edit a test edit). Order must match: Scan reports in walk
// order, so a duplicated or missing finding shows as a set mismatch.
func assertFindings(t *testing.T, got, want []Finding) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("finding count = %d, want %d; got:\n%s", len(got), len(want), findingsDump(got))
	}
	for i := range got {
		if got[i].Rule != want[i].Rule || got[i].File != want[i].File || got[i].Msg != want[i].Msg {
			t.Errorf("finding %d:\n got  %v\n want %v", i, got[i], want[i])
		}
	}
}

func findingsDump(fs []Finding) string {
	var b strings.Builder
	for _, f := range fs {
		b.WriteString(f.String())
		b.WriteString("\n")
	}
	return b.String()
}

// TestRuleHTTPOnlySource proves the checker rejects net/http outside
// internal/source (internal/app/bad.go) and accepts the identical import in
// a source subpackage (internal/source/ide/legit.go) in the same scan.
func TestRuleHTTPOnlySource(t *testing.T) {
	got := scanFixtures(t, "http-outside-source")
	assertFindings(t, got, []Finding{
		{
			Rule: RuleHTTPOnlySource,
			File: "internal/app/bad.go",
			Msg:  `cannot import "net/http": only internal/source/... may use HTTP (AGENTS.md 5.1)`,
		},
	})
}

// TestRulePresentationAppDoor proves cli/mcp/tui are refused internal/source
// and accepted through internal/app (both files live in the same tree).
func TestRulePresentationAppDoor(t *testing.T) {
	got := scanFixtures(t, "presentation-app-door")
	assertFindings(t, got, []Finding{
		{
			Rule: RulePresentationAppDoor,
			File: "internal/cli/bad.go",
			Msg:  `package internal/cli cannot import "github.com/aam9063/iberdrola-cli/internal/source": presentation goes through internal/app (docs/ARRANQUE.md 8.2)`,
		},
	})
}

// TestRuleTUINotCLI proves the TUI cannot borrow the CLI render kit.
func TestRuleTUINotCLI(t *testing.T) {
	got := scanFixtures(t, "tui-not-cli")
	assertFindings(t, got, []Finding{
		{
			Rule: RuleTUINotCLI,
			File: "internal/tui/bad.go",
			Msg:  `package internal/tui cannot import "github.com/aam9063/iberdrola-cli/internal/cli" (docs/ARRANQUE.md 8.2)`,
		},
		{
			Rule: RuleTUINotCLI,
			File: "internal/tui/nested.go",
			Msg:  `package internal/tui cannot import "github.com/aam9063/iberdrola-cli/internal/cli/sub" (docs/ARRANQUE.md 8.2)`,
		},
	})
}

// TestRulePureModelTariff proves three things in one scan: the os import,
// the plain time.Now call, and the ALIASED clock (tw.Import -> tw.Now) are
// all rejected; the model file that only receives time values stays clean.
func TestRulePureModelTariff(t *testing.T) {
	got := scanFixtures(t, "pure-model-tariff")
	assertFindings(t, got, []Finding{
		{
			Rule: RulePureModelTariff,
			File: "internal/model/aliased_now.go",
			Msg:  `time.Now used in package internal/model: the pure packages take time values from callers (docs/ARRANQUE.md 8.2)`,
		},
		{
			Rule: RulePureModelTariff,
			File: "internal/tariff/bad.go",
			Msg:  `package internal/tariff cannot import "os" (docs/ARRANQUE.md 8.2)`,
		},
		{
			Rule: RulePureModelTariff,
			File: "internal/tariff/bad.go",
			Msg:  `time.Now used in package internal/tariff: the pure packages take time values from callers (docs/ARRANQUE.md 8.2)`,
		},
	})
}

// TestRuleKeyringOnlyAuth proves a keyring import outside internal/auth is
// rejected and the identical import inside internal/auth is accepted.
func TestRuleKeyringOnlyAuth(t *testing.T) {
	got := scanFixtures(t, "keyring-only-auth")
	assertFindings(t, got, []Finding{
		{
			Rule: RuleKeyringOnlyAuth,
			File: "internal/cli/bad.go",
			Msg:  `cannot import keyring package "github.com/zalando/go-keyring": only internal/auth touches the keyring (AGENTS.md 5.1)`,
		},
	})
}

// TestRuleStdoutOnlyOutput proves four shapes of stream misuse outside
// internal/output are each rejected with their own message: the builtin
// println, a direct .Write on os.Stdout, fmt printing, and handing os.Stderr
// to another package (fmt.Fprint onto it).
func TestRuleStdoutOnlyOutput(t *testing.T) {
	got := scanFixtures(t, "stdout-only-output")
	assertFindings(t, got, []Finding{
		{
			Rule: RuleStdoutOnlyOutput,
			File: "internal/cli/builtin_println.go",
			Msg:  `builtin println writes to a process stream: output goes through internal/output (AGENTS.md 5.1)`,
		},
		{
			Rule: RuleStdoutOnlyOutput,
			File: "internal/cli/direct_write.go",
			Msg:  `os.Stdout written directly: every stream write goes through internal/output (AGENTS.md 5.1)`,
		},
		{
			Rule: RuleStdoutOnlyOutput,
			File: "internal/cli/dot_os.go",
			Msg:  `dot import "os" blinds the stdout rule: use a named import (AGENTS.md 5.1)`,
		},
		{
			Rule: RuleStdoutOnlyOutput,
			File: "internal/cli/fmt_print.go",
			Msg:  `fmt.Println writes outside internal/output (AGENTS.md 5.1: stdout only there)`,
		},
		{
			Rule: RuleStdoutOnlyOutput,
			File: "internal/cli/hand_off.go",
			Msg:  `os.Stderr handed to another package: only internal/output may own the streams (AGENTS.md 5.1)`,
		},
	})
}

// TestInPackageStreamReadIsAccepted pins the read exemption the rule needs
// to work over the real tree: internal/cli passes os.Stdout to a local,
// read-only detection helper exactly like palette.go does, and the checker
// accepts it (see the documented limitation: the local callee's body is not
// resolvable here).
func TestInPackageStreamReadIsAccepted(t *testing.T) {
	got := scanFixtures(t, "stdout-read-in-cli")
	assertFindings(t, got, nil)
}

// TestStreamExceptionThroughOutputInCmd pins the documented narrow
// exception: in cmd/, passing os.Stdout/os.Stderr to internal/output calls
// is legal (the write still happens inside output), and os.Exit — treated
// as process termination, not a stream write — produces no finding.
func TestStreamExceptionThroughOutputInCmd(t *testing.T) {
	got := scanFixtures(t, "stdout-cmd-through-output")
	assertFindings(t, got, nil)
}

// TestRuleAntiFloat proves the render path is refused float64 and float32
// identifiers AND strconv.ParseFloat, while an exact-decimal model file
// stays clean in the same scan.
func TestRuleAntiFloat(t *testing.T) {
	got := scanFixtures(t, "anti-float")
	assertFindings(t, got, []Finding{
		{
			Rule: RuleAntiFloat,
			File: "internal/cli/float_idents.go",
			Msg:  "float64 is banned here: energy and money are exact decimal (AGENTS.md 5.1), never float",
		},
		{
			Rule: RuleAntiFloat,
			File: "internal/cli/float_idents.go",
			Msg:  "float32 is banned here: energy and money are exact decimal (AGENTS.md 5.1), never float",
		},
		{
			Rule: RuleAntiFloat,
			File: "internal/cli/parsefloat.go",
			Msg:  "ParseFloat is banned here: energy and money are exact decimal (AGENTS.md 5.1), never float",
		},
	})
}

// TestRealTreeClean runs the exact check scripts/check.sh runs: the real
// repository must produce zero findings. A failure here lists the findings
// verbatim so whoever broke a rule sees which one without reading the test.
func TestRealTreeClean(t *testing.T) {
	got, err := Scan(repoRoot(t))
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("the real tree violates the architecture rules:\n%s", findingsDump(got))
	}
}

// TestAllowedEdgeConfigOutput freezes the CORE-02 decision: the
// internal/config -> internal/output edge is explicitly allowed, and it is
// not a rubber stamp — the real internal/config still imports output, so
// any future change to that closing of the contract shows up here loudly.
func TestAllowedEdgeConfigOutput(t *testing.T) {
	if !AllowedEdge("internal/config", "internal/output") {
		t.Fatal("config -> output must be recorded as the explicitly allowed edge (odd/reviews/CORE-02.md)")
	}
	for _, pair := range [][2]string{
		{"internal/config", "internal/cli"},
		{"internal/cli", "internal/output"},
		{"internal/config", "internal/config"},
	} {
		if AllowedEdge(pair[0], pair[1]) {
			t.Errorf("AllowedEdge(%s, %s) = true, want false", pair[0], pair[1])
		}
	}

	// The recorded edge describes reality: internal/config imports output.
	fset := token.NewFileSet()
	found := false
	dir := filepath.Join(repoRoot(t), "internal", "config")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("cannot read internal/config: %v", err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, e.Name()), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parse internal/config/%s: %v", e.Name(), err)
		}
		for _, imp := range f.Imports {
			if strings.Trim(imp.Path.Value, `"`) == testModule+"/internal/output" {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("the allowed edge internal/config -> internal/output is recorded, but internal/config no longer imports internal/output; update AllowedEdge and the CORE-02 review note together")
	}
}

// TestScanRequiresModuleRoot documents that Scan fails loudly (instead of
// silently skipping the module-internal rules) when its root has no go.mod.
func TestScanRequiresModuleRoot(t *testing.T) {
	if _, err := Scan(t.TempDir()); err == nil {
		t.Fatal("Scan of a directory without go.mod must fail loudly")
	}
}

// TestRuleDiagnosticsOnlyOutput proves the std log packages are rejected
// outside internal/output and accepted inside it: the owner's decision of
// 2026-11-30 closed the blind spot the first version declared. Two findings,
// one per import, because a dot or aliased import cannot hide an import path.
func TestRuleDiagnosticsOnlyOutput(t *testing.T) {
	got := scanFixtures(t, "log-outside-output")
	assertFindings(t, got, []Finding{
		{
			Rule: RuleDiagnosticsOnlyOutput,
			File: "internal/cli/logging.go",
			Msg:  `cannot import "log": diagnostics go through internal/output (AGENTS.md 5.1)`,
		},
		{
			Rule: RuleDiagnosticsOnlyOutput,
			File: "internal/cli/logging.go",
			Msg:  `cannot import "log/slog": diagnostics go through internal/output (AGENTS.md 5.1)`,
		},
	})
}
