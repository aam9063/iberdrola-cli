package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"runtime"

	"github.com/pelletier/go-toml/v2"

	"github.com/aam9063/iberdrola-cli/internal/output"
)

// Load reads the TOML configuration at path and merges it over Default(), so
// a file that only overrides one field keeps the compiled default for the
// rest and the tool works out of the box.
//
// Error taxonomy (docs/ARRANQUE.md §6.3):
//
//   - A missing file returns the defaults: no file is not an error.
//   - A file that cannot be decoded or validated, and a file whose POSIX
//     permissions are wider than 0600, are user-fixable conditions and map to
//     the usage type (exit 2): the config file is user input, like a flag.
//   - Anything else (unreadable path, unexpected stat failure) stays a plain
//     error: the CLI layer renders it as internal (exit 1).
//
// The permission check does not apply on Windows, where POSIX permission bits
// do not exist and access is governed by ACLs; this package does not pretend
// otherwise (docs/adr/0003-config-xdg.md). The file contents are never logged.
func Load(path string) (*Config, error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("config: cannot read %s: %w", path, err)
	}
	if info.IsDir() {
		return nil, usage(path, "is a directory, want a TOML file")
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		return nil, usage(path, fmt.Sprintf("has permissions %04o, want 0600: the config holds personal locations and must not be group or world readable (run: chmod 600 %s)", info.Mode().Perm(), path))
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("config: cannot read %s: %w", path, err)
	}

	cfg, err := decode(data)
	if err != nil {
		return nil, usage(path, err.Error())
	}
	if err := cfg.Validate(); err != nil {
		return nil, usage(path, fmt.Sprintf("is invalid: %v", err))
	}
	return cfg, nil
}

// usage wraps err's message in the typed error of docs/ARRANQUE.md §6.3 with
// the usage type (exit 2). The path appears at the head of the envelope
// message; the file contents are never included.
func usage(path string, message string) error {
	return output.NewError(output.TypeUsage, fmt.Sprintf("config: %s: %s", path, message))
}

// decode parses strict TOML and merges it over the compiled defaults. Unknown
// keys are rejected, because a typo silently ignored is a config bug the user
// cannot see. go-toml/v2 leaves absent keys untouched, so decoding over
// Default() is the merge: present keys override, absent keys keep defaults.
func decode(data []byte) (*Config, error) {
	cfg := Default()
	decoder := toml.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(cfg); err != nil {
		return nil, fmt.Errorf("is not a valid configuration: %w", err)
	}
	return cfg, nil
}
