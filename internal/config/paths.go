package config

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
)

// EnvLookup returns the value of an environment variable, or the empty string
// when the variable is unset. It exists so tests can drive path resolution
// with an injected table instead of the process environment, and so no global
// reads the environment at import time.
type EnvLookup func(key string) string

// OSEnv is the default EnvLookup backed by the process environment.
func OSEnv(key string) string { return os.Getenv(key) }

// Paths holds the local storage locations of iberdrola-cli (docs/ARRANQUE.md
// §7). Every entry lives under its XDG base directory with the app directory
// appended:
//
//	config:  $XDG_CONFIG_HOME/iberdrola-cli/config.toml
//	session: $XDG_STATE_HOME/iberdrola-cli/session (fallback when the
//	         keyring is unavailable; internal/auth owns the file itself)
//	data:    $XDG_DATA_HOME/iberdrola-cli/iberdrola.db
//	cache:   $XDG_CACHE_HOME/iberdrola-cli/
type Paths struct {
	// ConfigPath is the path of the TOML configuration file.
	ConfigPath string
	// SessionPath is the state-directory path used as the fallback store for
	// session tokens when no keyring exists (docs/ARRANQUE.md §7). Creating
	// and using that file, and its 0600 permissions, are owned by
	// internal/auth (P-06); this package only answers where it lives.
	SessionPath string
	// DataPath is the path of the SQLite database (watch state, events,
	// series cache).
	DataPath string
	// CacheDir is the directory that holds the response cache.
	CacheDir string
}

// baseSpec describes one base directory: the XDG variable, the home suffix
// used on Unix-like systems, and the Windows Shell variable used as the
// fallback when the XDG variable is unset.
type baseSpec struct {
	xdgVar   string
	unixPart string
	winVar   string
}

// baseSpecs list the four base directories of docs/ARRANQUE.md §7. On Windows
// the conventions are the well-known Shell variables: %AppData% for config,
// state and data (where os.UserConfigDir points) and %LocalAppData% for cache
// (where os.UserCacheDir points). XDG-style dot directories under the home
// directory are never invented there: Windows has no os.UserStateDir, and
// ARRANQUE §7 names no Windows state convention, so state falls back to
// %AppData% next to the config. See docs/adr/0003-config-xdg.md.
var baseSpecs = [4]baseSpec{
	{"XDG_CONFIG_HOME", ".config", "AppData"},
	{"XDG_STATE_HOME", ".local/state", "AppData"},
	{"XDG_DATA_HOME", ".local/share", "AppData"},
	{"XDG_CACHE_HOME", ".cache", "LocalAppData"},
}

// ResolvePaths resolves the storage locations honouring the XDG base
// directory variables. Relative XDG values are ignored, as the XDG
// specification demands. It never touches the filesystem; use EnsureDirs
// to create the directories.
func ResolvePaths(lookup EnvLookup) (Paths, error) {
	return ResolvePathsFor(runtime.GOOS, lookup)
}

// ResolvePathsFor resolves the storage locations as if the process ran on
// goos ("windows" or a Unix-like value), so tests cover both conventions on
// any machine. ResolvePaths calls it with runtime.GOOS.
func ResolvePathsFor(goos string, lookup EnvLookup) (Paths, error) {
	if lookup == nil {
		lookup = OSEnv
	}
	bases := make([]string, len(baseSpecs))
	for i := range baseSpecs {
		spec := &baseSpecs[i]
		base := lookup(spec.xdgVar)
		if !isBaseDir(goos, base) {
			var err error
			base, err = fallbackBase(goos, spec, lookup)
			if err != nil {
				return Paths{}, err
			}
		}
		bases[i] = base
	}
	return Paths{
		ConfigPath:  joinFor(goos, bases[0], "iberdrola-cli", "config.toml"),
		SessionPath: joinFor(goos, bases[1], "iberdrola-cli", "session"),
		DataPath:    joinFor(goos, bases[2], "iberdrola-cli", "iberdrola.db"),
		CacheDir:    joinFor(goos, bases[3], "iberdrola-cli"),
	}, nil
}

// fallbackBase resolves one base directory when its XDG variable is unset or
// relative: a Windows Shell variable on Windows, or HOME plus the
// conventional suffix elsewhere.
func fallbackBase(goos string, spec *baseSpec, lookup EnvLookup) (string, error) {
	if goos == "windows" {
		base := lookup(spec.winVar)
		if base == "" {
			return "", fmt.Errorf("config: cannot determine the base directory: %s is unset and %%%s%% is not set", spec.xdgVar, spec.winVar)
		}
		return base, nil
	}
	home := lookup("HOME")
	if home == "" {
		return "", fmt.Errorf("config: cannot determine the base directory: %s is unset and HOME is not set", spec.xdgVar)
	}
	return joinFor(goos, home, spec.unixPart), nil
}

// isBaseDir reports whether dir is a usable, absolute base directory for
// goos. A relative XDG value must be ignored per the XDG base directory
// specification, and each goos carries its own absolute-path rules, so the
// check follows the goos, not the host.
func isBaseDir(goos, dir string) bool {
	if dir == "" {
		return false
	}
	if goos == "windows" {
		return isWindowsAbsolute(dir)
	}
	return path.IsAbs(dir)
}

// isWindowsAbsolute judges a Windows absolute path without asking the host.
// filepath.IsAbs answers for the machine running the code, which is exactly
// what must not happen when resolving paths for another system: on macOS it
// says `C:\Users\u` is relative, and the base directory is thrown away.
func isWindowsAbsolute(dir string) bool {
	if len(dir) >= 3 && isASCIILetter(dir[0]) && dir[1] == ':' && (dir[2] == '\\' || dir[2] == '/') {
		return true
	}
	return strings.HasPrefix(dir, `\\`) // UNC share
}

func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// joinFor joins path elements with the separator of goos, so a resolution
// "as if on linux" never mixes in the host separator (this matters on a
// Windows machine, where filepath.Join would rewrite "/" to "\").
// joinFor joins path elements with the separator of the TARGET goos, never
// the host's. Resolving the Windows layout on macOS must still produce
// `C:\Users\u\AppData\Roaming\iberdrola-cli\config.toml`; using
// filepath.Join here leaked the host and mixed separators (caught by CI, not
// by the local Windows run — the two agreed by accident).
func joinFor(goos string, elems ...string) string {
	joined := path.Join(elems...)
	if goos != "windows" {
		return joined
	}
	return strings.ReplaceAll(joined, "/", `\`)
}

// EnsureDirs creates every directory behind the paths (config, state, data
// and cache) with permission 0700, because each holds personal locations
// (docs/ARRANQUE.md §7). It is idempotent and does nothing when a directory
// already exists. On Windows, 0700 is documented in
// docs/adr/0003-config-xdg.md as best effort: Windows carries no POSIX mode
// bits, and the code does not pretend otherwise.
func (p Paths) EnsureDirs() error {
	dirs := []string{
		filepath.Dir(p.ConfigPath),
		filepath.Dir(p.SessionPath),
		filepath.Dir(p.DataPath),
		p.CacheDir,
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("config: cannot create directory %s: %w", dir, err)
		}
	}
	return nil
}
