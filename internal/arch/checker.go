// Package arch turns the hard restrictions of AGENTS.md 5.1 and
// docs/ARRANQUE.md 8.2 into failing checks: a lightweight go/parser+go/ast
// walk over the repository or any synthetic tree. testdata/arch/ holds the
// deliberately bad examples that prove every check bites — ARCH-01's
// acceptance criterion is "cada regla tiene un test que falla con un ejemplo
// malo", so the tests assert exact rejection messages, not merely errors.
//
// The checks are syntactic by design: no type information, no new dependency,
// no network. The blind spots a parse-tree scan cannot see are documented on
// each rule constant and summarised in testdata/arch/README.md.
package arch

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// Rule identifiers returned in Finding.Rule. Keep them stable: tests and
// reviews match on them.
const (
	// RuleHTTPOnlySource (AGENTS.md 5.1): only internal/source/... imports
	// net/http; no other package does HTTP. Blind spot: raw sockets through
	// crypto/tls or net are NOT banned — the rule tracks the net/http import
	// every HTTP client of this stack goes through.
	RuleHTTPOnlySource = "http-only-source"

	// RulePresentationAppDoor (docs/ARRANQUE.md 8.2): internal/cli,
	// internal/mcp and internal/tui never import internal/source; they go
	// through internal/app.
	RulePresentationAppDoor = "presentation-app-door"

	// RuleTUINotCLI (docs/ARRANQUE.md 8.2): internal/tui never imports
	// internal/cli.
	RuleTUINotCLI = "tui-not-cli"

	// RulePureModelTariff (docs/ARRANQUE.md 8.2): internal/model and
	// internal/tariff do not import os, do not use time.Now. The net/http
	// clause of the same 8.2 line is already rejected everywhere by
	// RuleHTTPOnlySource, so no second check reports it. Blind spots: dot
	// imports of time or os, and a clock value obtained in some other
	// package and passed in — both need type or dataflow information.
	RulePureModelTariff = "pure-model-tariff"

	// RuleKeyringOnlyAuth (AGENTS.md 5.1): only internal/auth imports a
	// keyring library. keyringPackages lists the Go keyring stacks this
	// project may adopt (AGENTS.md 9: llavero pure Go); extend the list
	// when AUTH-01 lands its chosen one.
	RuleKeyringOnlyAuth = "keyring-only-auth"

	// RuleStdoutOnlyOutput (AGENTS.md 5.1): nothing writes to stdout or
	// stderr outside internal/output — no builtin print/println, no
	// fmt.Print*. os.Stdout/os.Stderr must flow only into calls of
	// internal/output (the cmd/ main exception, which hands the streams to
	// output.Plain/output.Diag and calls os.Exit — treated here as process
	// termination, not a stream write, so os.Exit itself is not banned).
	// Three verdicts, one message each: a direct .Write on the stream, a
	// hand-off to another package, and any other use (assignment, return
	// value, struct field...) that would let the stream escape the
	// boundary. Passing a stream to a function LOCAL to the same package —
	// as internal/cli does for its read-only terminal detection through
	// f.Stat — is accepted as an in-package use: the callee is under the
	// same scan, but its body is not resolvable, so a local function that
	// WRITES the stream it receives is a documented limitation covered by
	// the review gate. Blind spots: anything inside third-party
	// dependencies.
	RuleStdoutOnlyOutput = "stdout-only-output"

	// RuleDiagnosticsOnlyOutput (AGENTS.md 5.1, decided by the owner on
	// 2026-11-30): the std log and log/slog packages are banned outside
	// internal/output. Their loggers write to stderr by default, which is
	// the same process stream this project keeps behind one door, and a
	// stray log line is exactly the diagnostic that escapes review. This
	// closes the blind spot the first version of the suite declared.
	RuleDiagnosticsOnlyOutput = "diagnostics-only-output"

	// RuleAntiFloat (AGENTS.md 5.1): no float64 or float32 identifier and no
	// ParseFloat call in internal/model, internal/tariff or the render path
	// internal/cli; energy and money are exact decimal. This check is the
	// authoritative anti-float gate (it also covers internal/cli); the
	// float64 grep in scripts/check.sh remains as a redundant belt for
	// model/tariff.
	RuleAntiFloat = "anti-float"
)

// AllowedEdge records an internal-package edge explicitly permitted even
// though a future stricter rule might forbid it. CORE-02 decided that
// internal/config -> internal/output is right (output owns the 6.3 error
// contract into which config's Load classifies), and ARCH-01 freezes that
// decision so a future strict import rule cannot silently break it.
func AllowedEdge(from, to string) bool {
	return from == "internal/config" && to == "internal/output"
}

// Finding is one violation of one rule at one file position of the scanned
// root. Msg is stable plain English, suited to exact-match assertions.
type Finding struct {
	Rule string
	File string // slash-separated path relative to the scanned root
	Line int
	Msg  string
}

func (f Finding) String() string {
	return fmt.Sprintf("%s: %s:%d: %s", f.Rule, f.File, f.Line, f.Msg)
}

// presentationPackages must reach sources only through internal/app (8.2).
var presentationPackages = []string{"internal/cli", "internal/mcp", "internal/tui"}

// purePackages must not import os and must not see a clock (8.2).
var purePackages = []string{"internal/model", "internal/tariff"}

// floatPackages are the pure packages plus the render path (5.1 anti-float).
var floatPackages = []string{"internal/model", "internal/tariff", "internal/cli"}

// keyringPackages lists the Go keyring stacks this project may adopt
// (AGENTS.md 9: llavero pure Go); extend when AUTH-01 lands.
var keyringPackages = []string{
	"github.com/zalando/go-keyring",
	"github.com/99designs/keyring",
	"github.com/godbus/dbus/v5",
	"github.com/godbus/dbus",
}

// skippedDirs are never walked: testdata carries the deliberately bad
// fixtures, and the strict scan of the real tree must not read them.
var skippedDirs = map[string]bool{
	"testdata": true, "bin": true, ".git": true, "vendor": true, "node_modules": true,
}

var moduleRe = regexp.MustCompile(`(?m)^module\s+(\S+)\s*$`)

// modulePath reads the module directive of the go.mod at root. A missing or
// directive-less go.mod is an error — not an empty module — so scanning a
// directory that is not a module root fails loudly instead of silently
// skipping every module-internal rule.
func modulePath(root string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", fmt.Errorf("arch: cannot read %s: %w", filepath.Join(root, "go.mod"), err)
	}
	m := moduleRe.FindSubmatch(data)
	if m == nil {
		return "", fmt.Errorf("arch: no module directive in %s", filepath.Join(root, "go.mod"))
	}
	return strings.TrimSpace(string(m[1])), nil
}

// Scan walks root (a module root with its go.mod) and returns every
// architecture-rule violation it can see, in walk order. _test.go files are
// skipped: the rules govern the shipped binary.
func Scan(root string) ([]Finding, error) {
	mod, err := modulePath(root)
	if err != nil {
		return nil, err
	}
	return ScanTree(root, mod)
}

// ScanTree walks root assuming module path mod, without reading go.mod. The
// rule tests use it to scan the synthetic fixture trees under testdata/arch/,
// which import the real module path but carry no go.mod of their own.
func ScanTree(root, mod string) ([]Finding, error) {
	var findings []Finding
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != root && skippedDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		ff, err := checkFile(p, rel, mod)
		if err != nil {
			return err
		}
		findings = append(findings, ff...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return findings, nil
}

// dirPackage maps a file path (slash-separated, relative to the root) to its
// package directory below internal/, or "" when the file is not under
// internal/. internal/source/ide/parse.go -> "internal/source/ide".
func dirPackage(rel string) string {
	dir := path.Dir(rel)
	if dir == "internal" || !strings.HasPrefix(dir, "internal/") {
		return ""
	}
	return dir
}

// isCmdMain reports whether the file sits under cmd/, which carries the
// documented stream exception of RuleStdoutOnlyOutput.
func isCmdMain(rel string) bool {
	dir := path.Dir(rel)
	return dir == "cmd" || strings.HasPrefix(dir, "cmd/")
}

func checkFile(abs, rel, mod string) ([]Finding, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, abs, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	c := &fileChecker{
		fset:        fset,
		file:        rel,
		pkg:         dirPackage(rel),
		cmdMain:     isCmdMain(rel),
		mod:         mod,
		imports:     map[string]string{}, // local identifier -> import path
		allowed:     map[ast.Expr]bool{}, // stream refs handed through output
		streamLocal: map[ast.Expr]bool{}, // stream refs passed to same-package funcs
		streamWrite: map[ast.Expr]bool{}, // stream refs written on directly
		handed:      map[ast.Expr]bool{}, // stream refs handed to other packages
	}
	c.collectImports(f.Imports)
	c.classifyStreams(f)
	ast.Inspect(f, func(n ast.Node) bool {
		c.inspect(n)
		return true
	})
	return c.findings, nil
}

type fileChecker struct {
	fset    *token.FileSet
	file    string
	pkg     string // package dir below internal/, or ""
	cmdMain bool
	mod     string
	imports map[string]string
	// Stream use classified before inspection (see RuleStdoutOnlyOutput).
	allowed     map[ast.Expr]bool
	streamLocal map[ast.Expr]bool
	streamWrite map[ast.Expr]bool
	handed      map[ast.Expr]bool
	findings    []Finding
}

func (c *fileChecker) add(rule string, pos token.Pos, format string, args ...any) {
	c.findings = append(c.findings, Finding{
		Rule: rule,
		File: c.file,
		Line: c.fset.Position(pos).Line,
		Msg:  fmt.Sprintf(format, args...),
	})
}

// nameFor returns the identifier an import is bound to: the alias when one is
// given, otherwise the last path element. Blank imports bind nothing and get
// "_", never matched by pkgOf. Dot imports are flagged per rule below.
func nameFor(spec *ast.ImportSpec) string {
	if spec.Name != nil {
		return spec.Name.Name
	}
	return path.Base(strings.Trim(spec.Path.Value, `"`))
}

func (c *fileChecker) collectImports(specs []*ast.ImportSpec) {
	for _, spec := range specs {
		p := strings.Trim(spec.Path.Value, `"`)
		c.imports[nameFor(spec)] = p
		if spec.Name != nil && spec.Name.Name == "." {
			// A dot import binds package members without any selector, so
			// every rule that keys on selectors goes blind. Flag it inside
			// the scope of the rule it would evade.
			switch {
			case p == "net/http":
				c.add(RuleHTTPOnlySource, spec.Pos(),
					"dot import %q blinds the HTTP rule: use a named import (AGENTS.md 5.1)", p)
			case p == "os":
				// os carries two rules: purity for model/tariff, and the
				// process streams for everything outside internal/output. A
				// dot import blinds both, so both are reported.
				if c.inPackage(purePackages) {
					c.add(RulePureModelTariff, spec.Pos(),
						"dot import %q blinds the purity rule: use a named import (docs/ARRANQUE.md 8.2)", p)
				}
				if c.pkg != "internal/output" {
					c.add(RuleStdoutOnlyOutput, spec.Pos(),
						"dot import %q blinds the stdout rule: use a named import (AGENTS.md 5.1)", p)
				}
			case p == "time":
				if c.inPackage(purePackages) {
					c.add(RulePureModelTariff, spec.Pos(),
						"dot import %q blinds the purity rule: use a named import (docs/ARRANQUE.md 8.2)", p)
				}
			case p == "fmt":
				if c.pkg != "internal/output" {
					c.add(RuleStdoutOnlyOutput, spec.Pos(),
						"dot import %q blinds the stdout rule: use a named import (AGENTS.md 5.1)", p)
				}
			case p == "strconv":
				if c.inPackage(floatPackages) {
					c.add(RuleAntiFloat, spec.Pos(),
						"dot import %q blinds the anti-float rule: use a named import (AGENTS.md 5.1)", p)
				}
			}
		}
	}
}

// inPackage reports whether the file's package is one of dirs.
func (c *fileChecker) inPackage(dirs []string) bool {
	for _, d := range dirs {
		if c.pkg == d {
			return true
		}
	}
	return false
}

// streamWriteMethod reports whether the os.File method writes to the stream.
// Methods that only read metadata (Fd, Name, Stat) stay out: reading
// stdout-ness for terminal or colour detection is a read, not a write.
func streamWriteMethod(name string) bool {
	return name == "Write" || name == "WriteString"
}

// classifyStreams sorts every os.Stdout/os.Stderr reference outside
// internal/output into its use context, so the selector check can give one
// precise message per reference (see RuleStdoutOnlyOutput).
func (c *fileChecker) classifyStreams(f *ast.File) {
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		qualified, isOutput, isLocal := false, false, false
		switch fun := call.Fun.(type) {
		case *ast.SelectorExpr:
			if q := c.pkgOf(fun.X); q != "" {
				qualified = true
				isOutput = q == c.mod+"/internal/output"
			}
		case *ast.Ident:
			// Unqualified call: a function local to this package, or a
			// builtin like len or a conversion. See the rule comment for
			// the in-package read limitation this accepts.
			isLocal = true
		}
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
			if c.osStreamRef(sel.X) != "" && c.pkg != "internal/output" {
				if streamWriteMethod(sel.Sel.Name) {
					c.streamWrite[sel.X] = true
				} else {
					// Fd, Name, Stat and friends READ the stream. Asking
					// whether stdout is a terminal is a read, not a write, and
					// refusing it would invite the next person to disable the
					// rule (internal/cli/palette.go already needs it).
					c.allowed[sel.X] = true
				}
			}
		}
		for _, arg := range call.Args {
			if c.osStreamRef(arg) == "" {
				continue
			}
			switch {
			case isOutput:
				c.allowed[arg] = true
			case qualified, !isLocal:
				c.handed[arg] = true
			case isLocal:
				c.streamLocal[arg] = true
			}
		}
		return true
	})
}

// pkgOf returns the import path bound to an identifier used as selector X, or
// "" when X is not a package name.
func (c *fileChecker) pkgOf(x ast.Expr) string {
	id, ok := x.(*ast.Ident)
	if !ok {
		return ""
	}
	return c.imports[id.Name]
}

// osStreamRef reports "os.Stdout" or "os.Stderr" for a selector expression
// whose package resolves to os (alias-aware), "" otherwise.
func (c *fileChecker) osStreamRef(e ast.Expr) string {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	if sel.Sel.Name != "Stdout" && sel.Sel.Name != "Stderr" {
		return ""
	}
	if c.pkgOf(sel.X) != "os" {
		return ""
	}
	return "os." + sel.Sel.Name
}
