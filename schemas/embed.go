// Package schemas embeds the published JSON Schemas of the command payloads
// (docs/ARRANQUE.md 4.1-4.3, 6.1, 6.2): one self-contained file per payload,
// strict (`additionalProperties: false`, `schema_version` as a const, decimal
// values as strings with a fixed scale pattern). The golden model tests
// under internal/model prove both ways: what the types emit validates against
// these schemas, and every deliberate schema violation is rejected.
//
// `iberdrola schema <command>` (AGENT-01) serves these files from this
// embed.FS. Changing a schema is its own PR with a schema_version bump (P-11).
package schemas

import "embed"

// FS holds every *.schema.json file, ready to be listed and served by
// AGENT-01 and read by the model golden/schema tests.
//
//go:embed *.schema.json
var FS embed.FS
