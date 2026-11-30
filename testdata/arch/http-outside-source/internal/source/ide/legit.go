//go:build ignore

// LEGITIMATE counterpart inside the same fixture tree: internal/source/ide
// is the one place where net/http is allowed, so scanning this tree must
// produce findings ONLY in internal/app (no false positive here).
package ide

import "net/http"

// client is the courteous HTTP client of the i-DE source; perfectly legal.
var client = &http.Client{}
