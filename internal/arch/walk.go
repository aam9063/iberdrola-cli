package arch

import (
	"go/ast"
	"strings"
)

// This file holds the small syntactic helpers shared by checker.go and
// rules.go: import path handling and alias resolution.

// importPath returns the unquoted path of an import spec.
func importPath(v *ast.BasicLit) string {
	return strings.Trim(v.Value, `"`)
}

// hasPathPrefix reports whether p equals the prefix (without trailing slash)
// or starts with it followed by a slash, so "internal/..." tree membership is
// decided without accidental sibling matches.
func hasPathPrefix(p, prefix string) bool {
	if prefix == "" {
		return false
	}
	prefix = strings.TrimSuffix(prefix, "/")
	return p == prefix || strings.HasPrefix(p, prefix+"/")
}

// isInternalSource reports whether p is the package internal/source or any of
// its subpackages, using the module path from go.mod.
func isInternalSource(mod, p string) bool {
	return hasPathPrefix(p, mod+"/internal/source")
}
