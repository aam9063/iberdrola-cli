#!/usr/bin/env bash
# scrub-fixtures.sh — anonymiser for pasted command output before it goes into
# a report, a PR body or a fixture under testdata/.
#
# Written new for iberdrola-cli: trafico-cli at commit 4e5d19d has no scrubbing
# script (its scripts/trim-fixtures.sh only trims XML payloads for size, it
# does not anonymise anything). This is a conservative sed-based pass over the
# input file; it is a helper, not a proof of anonymity — review the result by eye.
#
# What it replaces (with tokens that the testdata/ scan in check.sh does NOT
# re-flag: a scrubber whose output fails the scan turns the review loop into a
# loop with no exit):
#   - CUPS:    ES + 16 digits + 2 letters            -> SA-CUPS-0001
#   - IBAN:    country + 2 digits + 20 alphanumerics -> SA-IBAN-0001
#   - DNI:     8 digits + letter                     -> SA-DNI-0001
#   - NIE:     X/Y/Z + 7 digits + letter             -> SA-NIE-0001
#   - emails                                         -> redacted@example.invalid
#   - JWTs                                           -> SA-JWT-0001
#
# Usage: scripts/scrub-fixtures.sh <input> [output]
#   Without output, the scrubbed text is written to stdout.
#   With output, the scrubbed text is written to the file and a diff-style
#   notice to stderr. Never edits the input in place.
#
# Rules for the local loop (AGENTS.md section 2): "pasta toda salida por este
# script antes de pegarla en un informe o PR" — that is, it is a required step,
# but the last check is always the human's eye and the testdata/ scan in
# scripts/check.sh.
set -euo pipefail

# GNU sed is required: the patterns use `\b` word boundaries, which POSIX/BSD
# sed does not understand. A scrubber that silently stops matching is worse
# than no scrubber at all (P-07), so this fails loudly instead. On macOS,
# `brew install gnu-sed` provides `gsed`.
if command -v gsed >/dev/null 2>&1; then
  SED=gsed
elif sed --version 2>/dev/null | grep -q 'GNU sed'; then
  SED=sed
else
  echo "scrub-fixtures.sh: GNU sed required; BSD sed silently skips the patterns." >&2
  echo "scrub-fixtures.sh: on macOS run 'brew install gnu-sed' (provides gsed)." >&2
  exit 2
fi

usage() {
  echo "usage: scrub-fixtures.sh <input> [output]" >&2
}

[ "$#" -ge 1 ] && [ "$#" -le 2 ] || { usage; exit 2; }
input="$1"
[ -f "$input" ] || { echo "scrub-fixtures.sh: no such file: $input" >&2; exit 2; }
[ -r "$input" ] || { echo "scrub-fixtures.sh: not readable: $input" >&2; exit 2; }

# GNU sed only (checked above): `\b` keeps the boundaries, and no extended
# regex or GNU-only flags beyond that, so Linux, macOS+gsed and Git Bash agree.
scrub() {
  "$SED" \
    -e 's/ES[0-9]\{16\}[A-Za-z]\{2\}/SA-CUPS-0001/g' \
    -e 's/[A-Z][A-Z][0-9][0-9][A-Z0-9]\{10,\}/SA-IBAN-0001/g' \
    -e 's/\b[0-9]\{8\}[A-Z]\b/SA-DNI-0001/g' \
    -e 's/\b[XYZxyz][0-9]\{7\}[A-Z]\b/SA-NIE-0001/g' \
    -e 's/[A-Za-z0-9._%+-]*@[A-Za-z0-9.-]*\.[A-Za-z]\{2,\}/redacted@example.invalid/g' \
    -e 's/eyJ[A-Za-z0-9_-]\{10,\}\.[A-Za-z0-9_-]\{10,\}\.[A-Za-z0-9_-]\{5,\}/SA-JWT-0001/g' \
    "$1"
}

if [ "$#" -eq 1 ]; then
  scrub "$input"
else
  output="$2"
  scrub "$input" > "$output"
  echo "scrub-fixtures.sh: wrote scrubbed copy to $output (input untouched: $input)" >&2
  echo "scrub-fixtures.sh: review the result by eye; do not paste unscrubbed output." >&2
fi
