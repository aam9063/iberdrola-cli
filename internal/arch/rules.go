package arch

import (
	"go/ast"
)

// inspect dispatches one AST node to every rule. Each rule lives in one small
// func so the fixture tests can pin exact violation messages per construct.
func (c *fileChecker) inspect(n ast.Node) {
	switch node := n.(type) {
	case *ast.ImportSpec:
		c.checkImport(node)
	case *ast.SelectorExpr:
		c.checkSelector(node)
	case *ast.Ident:
		c.checkIdent(node)
	case *ast.CallExpr:
		c.checkCall(node)
	}
}

// --- imports ------------------------------------------------------------

func (c *fileChecker) checkImport(spec *ast.ImportSpec) {
	p := importPath(spec.Path)

	// Rule 1: net/http lives only in internal/source/...
	if p == "net/http" || hasPathPrefix(p, "net/http/") {
		if !hasPathPrefix(c.pkg, "internal/source") {
			c.add(RuleHTTPOnlySource, spec.Pos(),
				"cannot import %q: only internal/source/... may use HTTP (AGENTS.md 5.1)", p)
		}
	}

	// Rule 2: cli, mcp and tui never import internal/source; app is the door.
	if c.inPackage(presentationPackages) && isInternalSource(c.mod, p) {
		c.add(RulePresentationAppDoor, spec.Pos(),
			"package %s cannot import %q: presentation goes through internal/app (docs/ARRANQUE.md 8.2)", c.pkg, p)
	}

	// Rule 3: internal/tui never imports internal/cli. Prefix, not equality:
	// a subpackage of cli is the same violation.
	if c.pkg == "internal/tui" && hasPathPrefix(p, c.mod+"/internal/cli") {
		c.add(RuleTUINotCLI, spec.Pos(),
			"package internal/tui cannot import %q (docs/ARRANQUE.md 8.2)", p)
	}

	// Rule 4: internal/model and internal/tariff are pure.
	if p == "os" && c.inPackage(purePackages) {
		c.add(RulePureModelTariff, spec.Pos(),
			"package %s cannot import \"os\" (docs/ARRANQUE.md 8.2)", c.pkg)
	}

	// Rule 6b: the std log and log/slog packages, outside internal/output.
	// Their default logger writes to stderr, the same stream the project keeps
	// behind one door (AGENTS.md 5.1, decided 2026-11-30).
	if (p == "log" || p == "log/slog") && c.pkg != "internal/output" {
		c.add(RuleDiagnosticsOnlyOutput, spec.Pos(),
			"cannot import %q: diagnostics go through internal/output (AGENTS.md 5.1)", p)
	}

	// Rule 5: only internal/auth touches the keyring.
	for _, kp := range keyringPackages {
		if p == kp || hasPathPrefix(p, kp+"/") {
			if c.pkg != "internal/auth" {
				c.add(RuleKeyringOnlyAuth, spec.Pos(),
					"cannot import keyring package %q: only internal/auth touches the keyring (AGENTS.md 5.1)", p)
			}
			break
		}
	}
}

// --- selectors ----------------------------------------------------------

func (c *fileChecker) checkSelector(sel *ast.SelectorExpr) {
	switch sel.Sel.Name {
	// Rule 4: any reference to time.Now — with or without a call — in the
	// pure packages. Resolved through the import table, so aliases are
	// caught; dot imports of time are reported at import time instead.
	case "Now":
		if c.pkgOf(sel.X) == "time" && c.inPackage(purePackages) {
			c.add(RulePureModelTariff, sel.Sel.Pos(),
				"time.Now used in package %s: the pure packages take time values from callers (docs/ARRANQUE.md 8.2)", c.pkg)
		}

	// Rule 6: every os.Stdout/os.Stderr outside internal/output, classified
	// beforehand by classifyStreams into four use contexts (see the rule
	// constant); whatever falls through is a use that escapes the boundary,
	// such as an assignment or a returned stream.
	case "Stdout", "Stderr":
		if ref := c.osStreamRef(sel); ref != "" && c.pkg != "internal/output" {
			switch {
			case c.allowed[sel], c.streamLocal[sel]:
				// through-output: legal everywhere; in-package use: read
				// limitation documented on the rule.
			case c.streamWrite[sel]:
				c.add(RuleStdoutOnlyOutput, sel.Sel.Pos(),
					"%s written directly: every stream write goes through internal/output (AGENTS.md 5.1)", ref)
			case c.handed[sel]:
				c.add(RuleStdoutOnlyOutput, sel.Sel.Pos(),
					"%s handed to another package: only internal/output may own the streams (AGENTS.md 5.1)", ref)
			default:
				c.add(RuleStdoutOnlyOutput, sel.Sel.Pos(),
					"%s kept outside internal/output: only output may hold the streams (AGENTS.md 5.1)", ref)
			}
		}

	// Rule 7: ParseFloat in the render path or the pure packages.
	case "ParseFloat":
		if c.inPackage(floatPackages) {
			c.add(RuleAntiFloat, sel.Sel.Pos(),
				"ParseFloat is banned here: energy and money are exact decimal (AGENTS.md 5.1), never float")
		}
	}
}

// --- identifiers --------------------------------------------------------

// checkIdent is rule 7: float64/float32 identifiers anywhere in the render
// path or the pure packages.
func (c *fileChecker) checkIdent(id *ast.Ident) {
	if (id.Name == "float64" || id.Name == "float32") && c.inPackage(floatPackages) {
		c.add(RuleAntiFloat, id.Pos(),
			"%s is banned here: energy and money are exact decimal (AGENTS.md 5.1), never float", id.Name)
	}
}

// --- calls --------------------------------------------------------------

func (c *fileChecker) checkCall(call *ast.CallExpr) {
	// Rule 6: the builtin print/println write straight to stdout/stderr with
	// nothing to key on at import time.
	if id, ok := call.Fun.(*ast.Ident); ok && (id.Name == "print" || id.Name == "println") {
		if c.pkg != "internal/output" {
			c.add(RuleStdoutOnlyOutput, call.Pos(),
				"builtin %s writes to a process stream: output goes through internal/output (AGENTS.md 5.1)", id.Name)
		}
	}

	// Rule 6: fmt.Print* outside internal/output. fmt.Fprint onto a
	// caller-provided writer is legitimate render plumbing; a Fprint whose
	// argument stream is os.Stdout/os.Stderr is already refused by the
	// stream-reference check above, so it needs no separate verdict here.
	// cmd/ is NOT an exception for fmt.Print-style calls: its usage note
	// also goes through output.Plain, so the stream exception of rule 6
	// stays narrow (pass the streams to output, exit via os.Exit).
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok && c.pkgOf(sel.X) == "fmt" {
		switch sel.Sel.Name {
		case "Print", "Printf", "Println":
			if c.pkg != "internal/output" {
				c.add(RuleStdoutOnlyOutput, call.Pos(),
					"fmt.%s writes outside internal/output (AGENTS.md 5.1: stdout only there)", sel.Sel.Name)
			}
		}
	}
}
