#!/usr/bin/env bash
# check.sh is the single source of truth for the "green" gate of iberdrola-cli,
# adapted from trafico-cli (commit 4e5d19d). The Makefile and CI both delegate
# here; the linter list is defined only in this file.
#
# Usage: scripts/check.sh [--strict]
#   --strict  treat a missing optional tool (staticcheck, govulncheck) as a
#             failure instead of a skip.
#
# Runs on Linux, macOS and Git Bash on Windows. Does not require make
# (docs/adr/0001-workflow.md AO-2).
#
# Hooks for checks whose packages do not exist yet (docs/ARRANQUE.md section 12)
# are deliberately gated on the package being present, so they must NOT fail
# by absence: each one switches itself on in its own task (ARCH-01, CORE-01).
set -euo pipefail

strict=false
for arg in "$@"; do
  case "$arg" in
    --strict) strict=true ;;
    *)
      echo "check.sh: unknown argument: $arg" >&2
      exit 2
      ;;
  esac
done

# Always run from the repository root, whatever the caller's cwd is.
cd "$(dirname "$0")/.."

step() { echo "==> $*"; }
fail() { step "check: FAILED at: $*"; exit 1; }

skip_or_fail() {
  local tool="$1"
  if [ "$strict" = true ]; then
    echo "FAIL: $tool is required with --strict (CI installs it)" >&2
    exit 1
  fi
  echo "SKIP: $tool not installed (CI installs it)"
}

step "gofmt"
unformatted="$(gofmt -l .)"
if [ -n "$unformatted" ]; then
  echo "gofmt found unformatted files:" >&2
  echo "$unformatted" >&2
  fail "gofmt"
fi

step "go build ./..."
go build ./... || fail "go build ./..."

step "go vet ./..."
go vet ./... || fail "go vet ./..."

if command -v staticcheck >/dev/null 2>&1; then
  step "staticcheck ./..."
  staticcheck ./... || fail "staticcheck"
else
  skip_or_fail staticcheck
fi

if command -v govulncheck >/dev/null 2>&1; then
  step "govulncheck ./..."
  govulncheck ./... || fail "govulncheck"
  # Reachability depends on the target system, not on the host: a finding can
  # be reachable only in a Linux build (the keyring talks D-Bus there, which
  # ends in net.Dial) and stay invisible on Windows. CI runs on three systems;
  # this second pass makes the local loop see what the Linux job would.
  step "govulncheck (linux reachability)"
  GOOS=linux GOARCH=amd64 govulncheck ./... || fail "govulncheck (linux)"
else
  skip_or_fail govulncheck
fi

# Import-graph and hard-rule tests (AGENTS.md 5.1). Gated on the package:
# enabled by ARCH-01, and must not fail while ./internal/arch is absent.
if [ -d internal/arch ]; then
  step "go test ./internal/arch (architecture import-graph test)"
  go test ./internal/arch || fail "architecture test"
else
  echo "SKIP: internal/arch does not exist yet (ARCH-01 enables this test)"
fi

# Fixtures without personal data (AGENTS.md 5.1). Implemented for real here
# because it is cheap and does not need a Go package. Done with plain
# grep -E (no -P) so it runs the same on Linux, macOS and Git Bash on Windows.
# Scans testdata/ for CUPS-like tokens, DNI/NIE, IBAN and JWT.
step "fixtures: scanning testdata/ for personal data"
# Fixture leak lists live in a private temp dir that honours TMPDIR and is
# removed on every exit path, including failures (inherited fix from the
# review of OPS-01: fixed /tmp paths leaked on early exit and clashed between
# concurrent runs).
: "${TMPDIR:=/tmp}"
leakdir="$(mktemp -d "$TMPDIR/iberdrola-fixtures.XXXXXX")"
trap 'rm -rf "$leakdir"' EXIT INT TERM
leaks_found=false
# CUPS: ES + 16 digits + 2 letters.
if grep -rInE '(^|[^0-9A-Za-z])ES[0-9]{16}[A-Za-z]{2}([^0-9A-Za-z]|$)' testdata/ >"$leakdir/cups.txt" 2>/dev/null; then
  leaks_found=true
fi
# IBAN: country code + 2 check digits + 20+ alphanumeric characters.
if grep -rInE '(^|[^0-9A-Za-z])[A-Z]{2}[0-9]{2}([A-Z0-9]{10,26})([^0-9A-Za-z]|$)' testdata/ >"$leakdir/iban.txt" 2>/dev/null; then
  leaks_found=true
fi
# DNI: 8 digits + letter, or NIE: X/Y/Z + 7 digits + letter.
if grep -rInE '(^|[^0-9A-Za-z])([0-9]{8}|[XYZ][0-9]{7})[A-Z]([^0-9A-Za-z]|$)' testdata/ >"$leakdir/dni.txt" 2>/dev/null; then
  leaks_found=true
fi
# JWT: three base64url segments separated by dots.
if grep -rInE 'eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{5,}' testdata/ >"$leakdir/jwt.txt" 2>/dev/null; then
  leaks_found=true
fi
if [ "$leaks_found" = true ]; then
  echo "FAIL: possible personal data found in testdata/:" >&2
  cat "$leakdir"/*.txt 2>/dev/null >&2
  echo "Scrub it with scripts/scrub-fixtures.sh before committing." >&2
  fail "fixtures personal-data scan"
fi

# No float64 for kWh or prices (AGENTS.md 5.1). Gated on the package:
# enabled by CORE-01/ARCH-01 per package, and must not fail by absence.
for pkg in model tariff; do
  if [ -d "internal/$pkg" ]; then
    step "anti-float: scanning internal/$pkg for float64"
    if grep -rn 'float64' internal/"$pkg"/; then
      echo "FAIL: float64 found in internal/$pkg; energy and money are exact decimal" >&2
      fail "anti-float in internal/$pkg"
    fi
  else
    echo "SKIP: internal/$pkg does not exist yet (ARCH-01 enables this check)"
  fi
done

# docs/cli-spec.md must match the binary (AGENTS.md 5.1). Gated on the binary:
# enabled by AGENT-01, and must not fail while ./bin/iberdrola is absent.
if [ -x bin/iberdrola ]; then
  step "iberdrola docs spec --check"
  ./bin/iberdrola docs spec --check || fail "docs spec --check"
else
  echo "SKIP: bin/iberdrola not built; skipping docs spec --check (AGENT-01 enables it)"
fi

step "go test ./..."
go test ./... || fail "go test ./..."

echo "==> check: OK (all steps passed)"
