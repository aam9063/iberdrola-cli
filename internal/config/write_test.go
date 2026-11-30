package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/aam9063/iberdrola-cli/internal/output"
)

func TestSaveRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config.toml")
	cfg := &Config{Source: SourceIDE, Aliases: map[string]string{"casa": "ES0000000000000000AA"}}
	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.Source != cfg.Source || got.Aliases["casa"] != cfg.Aliases["casa"] {
		t.Fatalf("round trip = %+v, want %+v", got, cfg)
	}
}

func TestSaveSetsFilePermissions0600(t *testing.T) {
	skipWindowsNoModeBits(t)
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := Save(path, Default()); err != nil {
		t.Fatalf("Save: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("file permissions %04o, want 0600", perm)
	}
}

func TestSaveOverPreviousFile(t *testing.T) {
	path := writeTestConfig(t, "source = \"ide\"\n")
	updated := Default()
	if err := Save(path, updated); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.Source != SourceDatadis {
		t.Errorf("Source = %q, want the saved default", got.Source)
	}
}

func TestSaveNilConfig(t *testing.T) {
	if err := Save(filepath.Join(t.TempDir(), "config.toml"), nil); err == nil {
		t.Fatal("want an error for a nil config")
	}
}

// TestSaveFailureLeavesPreviousFileIntact makes the destination directory
// read-only (POSIX mode 0500) so the temporary file cannot even be created;
// the write fails before any rename, so the previous file must be byte for
// byte intact. POSIX skip: Windows carries no POSIX mode bits the process can
// enforce, so the injection cannot run there (docs/adr/0003-config-xdg.md).
func TestSaveFailureLeavesPreviousFileIntact(t *testing.T) {
	skipWindowsNoModeBits(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	sentinel := []byte("source = \"ide\"\n")
	if err := os.WriteFile(path, sentinel, 0o600); err != nil {
		t.Fatalf("seed file: %v", err)
	}
	// Restore the directory mode in teardown, so TempDir removal works.
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatalf("chmod dir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	err := Save(path, Default())
	if err == nil {
		t.Fatal("Save onto a read-only directory must fail")
	}
	ggot, readErr := os.ReadFile(path)
	if readErr != nil {
		t.Fatalf("read previous file: %v", readErr)
	}
	if string(ggot) != string(sentinel) {
		t.Errorf("previous file content = %q, want %q", ggot, sentinel)
	}
	info, statErr := os.Stat(path)
	if statErr != nil {
		t.Fatalf("previous file missing after failed Save: %v", statErr)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("previous file permissions changed to %04o", perm)
	}
}

// TestSaveFailureLeavesNoTemporaryFile checks that a failed write does not
// leave a temporary file behind, so a broken run never litters the config
// directory.
func TestSaveFailureLeavesNoTemporaryFile(t *testing.T) {
	skipWindowsNoModeBits(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatalf("chmod dir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	if err := Save(path, Default()); err == nil {
		t.Fatal("Save onto a read-only directory must fail")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	for _, entry := range entries {
		t.Errorf("read-only directory should be empty after the failed Save, found %q", entry.Name())
	}
}

// TestSaveRefusesAnInvalidConfig pins the symmetry between Save and Load: a
// config that Load would reject must never be written, or the next run fails
// to start with no hint about who wrote it.
func TestSaveRefusesAnInvalidConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	err := Save(path, &Config{Source: "zz"})
	if err == nil {
		t.Fatal("want an error when saving an invalid source")
	}
	if code := output.ExitCodeFor(err); code != output.ExitUsage {
		t.Errorf("exit code = %d, want %d (usage)", code, output.ExitUsage)
	}
	if _, statErr := os.Stat(path); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("nothing must be written for an invalid config, stat err = %v", statErr)
	}
}
