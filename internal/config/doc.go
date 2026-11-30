// Package config is the single place that answers "where does this live on
// this machine" (XDG paths, docs/ARRANQUE.md §7) and the single place that
// writes configuration to disk, atomically, with 0600 permissions.
//
// This package never reads, writes or logs credentials (P-06): credentials
// and session tokens live in the system keyring, owned by internal/auth.
// It also never logs file contents; error messages carry paths only.
//
// Configuration covers only what docs/ARRANQUE.md §7 names. Sections without
// a consumer yet (notification sinks, thresholds) are deliberately not
// modelled here; see docs/adr/0003-config-xdg.md.
package config
