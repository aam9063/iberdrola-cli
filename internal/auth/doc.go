// Package auth is the single owner of system-credential handling for
// iberdrola-cli (docs/ARRANQUE.md §8.2, D-04): it stores credentials and
// session tokens for the three sources in the OS keyring and redacts every
// error and debug representation before it can leave the package.
//
// The package exports the surface the future command layer (part 2 of
// AUTH-01) calls per source: StorePassword, StoreSession, Load, Status and
// Logout. Source clients call Load to obtain the stored token; nothing
// outside internal/auth ever imports a keyring library (AGENTS.md §5.1,
// enforced by internal/arch).
//
// Hard guarantees, each pinned by a test:
//
//   - no credential value, and not even a prefix of one, ever appears in any
//     error message, status struct or String/GoString output;
//   - credentials live only in the keyring: nothing in this package touches
//     the config file or stdout;
//   - a backend failure is a clean typed error (docs/ARRANQUE.md §6.3), not
//     a panic or a hang.
package auth
