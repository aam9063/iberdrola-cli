package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aam9063/iberdrola-cli/internal/output"
)

// writeTestConfig is a helper the load and write tests share: it makes a
// temporary config file under a fresh temporary directory and returns its
// path. t.TempDir is removed by the test framework in teardown, and TempDir
// keeps every scratch byte outside the worktree.
func writeTestConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("writing test config: %v", err)
	}
	return path
}

func TestLoadMissingFileGivesDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "does", "not", "exist", "config.toml")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load(missing): %v", err)
	}
	want := Default()
	if cfg.Source != want.Source || len(cfg.Aliases) != len(want.Aliases) {
		t.Fatalf("Load(missing) = %+v, want %+v", cfg, want)
	}
}

func TestLoadPartialFileKeepsDefaults(t *testing.T) {
	path := writeTestConfig(t, "aliases.casa = \"ES0000000000000000AA\"\n")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Source != SourceDatadis {
		t.Errorf("Source = %q, want the D-03 default %q", cfg.Source, SourceDatadis)
	}
	if got := cfg.Aliases["casa"]; got != "ES0000000000000000AA" {
		t.Errorf("Aliases[\"casa\"] = %q", got)
	}
}

func TestLoadOverridesSource(t *testing.T) {
	path := writeTestConfig(t, "source = \"ide\"\n")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Source != SourceIDE {
		t.Errorf("Source = %q, want %q", cfg.Source, SourceIDE)
	}
}

func TestLoadMalformedTOMLIsUsage(t *testing.T) {
	for name, content := range map[string]string{
		"syntax":           "source = [unclosed\n",
		"unknown key":      "secreto = \"x\"\n",
		"invalid source":   "source = \"somewhere\"\n",
		"empty alias":      "source = \"ide\"\n[aliases]\ncasa = \"\"\n",
		"unsafe alias key": "[aliases]\n\"../low\" = \"x\"\n",
	} {
		t.Run(name, func(t *testing.T) {
			path := writeTestConfig(t, content)
			cfg, err := Load(path)
			if cfg != nil {
				t.Errorf("Load returned a config for a bad file")
			}
			var typed *output.Error
			if !errors.As(err, &typed) || typed.Type != output.TypeUsage {
				t.Fatalf("Load error = %v, want a usage error (the file is user input)", err)
			}
			if typed.ExitCode != int(output.ExitUsage) {
				t.Errorf("exit code = %d, want %d", typed.ExitCode, output.ExitUsage)
			}
			if got := typed.Error(); got == "" || len(got) > 500 {
				t.Errorf("message = %q, want a concise message", got)
			}
		})
	}
}

func TestLoadRejectsDirectory(t *testing.T) {
	dir := t.TempDir()
	_, err := Load(dir)
	var typed *output.Error
	if !errors.As(err, &typed) || typed.Type != output.TypeUsage {
		t.Fatalf("Load(dir) error = %v, want a usage error", err)
	}
}

func TestLoadRejectsWidePermissions(t *testing.T) {
	skipWindowsNoModeBits(t)
	path := writeTestConfig(t, "source = \"ide\"\n")
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	_, err := Load(path)
	var typed *output.Error
	if !errors.As(err, &typed) || typed.Type != output.TypeUsage {
		t.Fatalf("Load(0644) error = %v, want a usage error", err)
	}
}

func TestLoadAcceptsTightPermissions(t *testing.T) {
	skipWindowsNoModeBits(t)
	path := writeTestConfig(t, "source = \"ide\"\n")
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	if _, err := Load(path); err != nil {
		t.Fatalf("Load(0600): %v", err)
	}
}

func TestErrorMessageNeverCarriesFileContents(t *testing.T) {
	path := writeTestConfig(t, "secreto = \"yellow-tomato-andes\"\n")
	_, err := Load(path)
	if err == nil {
		t.Fatal("want an error")
	}
	if got := err.Error(); strings.Contains(got, "yellow-tomato-andes") {
		t.Errorf("error message must not carry file contents, got %q", got)
	}
}

// TestLoadUnreadablePathIsInternal pins the other half of the error contract
// (ARRANQUE 6.3): a genuine read failure is not user input, so it must be
// internal (exit 1), not usage (exit 2). A path with a NUL byte cannot be
// stat'ed on any platform, which makes the case deterministic everywhere.
func TestLoadUnreadablePathIsInternal(t *testing.T) {
	_, err := Load("in\x00valid/config.toml")
	if err == nil {
		t.Fatal("want an error for an unreadable path")
	}
	var typed *output.Error
	if errors.As(err, &typed) {
		t.Fatalf("a read failure must not be a typed user error, got type %q", typed.Type)
	}
	if code := output.ExitCodeFor(err); code != output.ExitInternal {
		t.Errorf("exit code = %d, want %d (internal)", code, output.ExitInternal)
	}
	if !strings.Contains(err.Error(), "cannot read") {
		t.Errorf("the message must say it could not read, got %q", err.Error())
	}
}

// TestUsageMessagesDoNotRepeatThePath pins the shape of the usage envelope:
// the path is announced once by usage(), so the inner message must not repeat
// it (it used to print "config: <path>: config: <path> is …").
func TestUsageMessagesDoNotRepeatThePath(t *testing.T) {
	path := writeTestConfig(t, "source = \"zz\"\n")
	_, err := Load(path)
	if err == nil {
		t.Fatal("want an error for an invalid source")
	}
	if got := strings.Count(err.Error(), path); got != 1 {
		t.Errorf("the path must appear exactly once in %q, found %d", err.Error(), got)
	}
}
