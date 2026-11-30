package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// envTable builds an EnvLookup from a fixed map, so tests drive path
// resolution without touching the process environment.
func envTable(t *testing.T, values map[string]string) EnvLookup {
	t.Helper()
	return func(key string) string { return values[key] }
}

func TestResolvePathsWithXDG(t *testing.T) {
	paths, err := ResolvePathsFor("linux", envTable(t, map[string]string{
		"XDG_CONFIG_HOME": "/cfg",
		"XDG_STATE_HOME":  "/st",
		"XDG_DATA_HOME":   "/data",
		"XDG_CACHE_HOME":  "/cache",
	}))
	if err != nil {
		t.Fatalf("ResolvePathsFor: %v", err)
	}
	want := Paths{
		ConfigPath:  "/cfg/iberdrola-cli/config.toml",
		SessionPath: "/st/iberdrola-cli/session",
		DataPath:    "/data/iberdrola-cli/iberdrola.db",
		CacheDir:    "/cache/iberdrola-cli",
	}
	if paths != want {
		t.Fatalf("resolved %+v, want %+v", paths, want)
	}
}

func TestResolvePathsHomeFallbackUnix(t *testing.T) {
	paths, err := ResolvePathsFor("linux", envTable(t, map[string]string{"HOME": "/home/u"}))
	if err != nil {
		t.Fatalf("ResolvePathsFor: %v", err)
	}
	if paths.ConfigPath != "/home/u/.config/iberdrola-cli/config.toml" {
		t.Errorf("ConfigPath = %s", paths.ConfigPath)
	}
	if paths.SessionPath != "/home/u/.local/state/iberdrola-cli/session" {
		t.Errorf("SessionPath = %s", paths.SessionPath)
	}
	if paths.DataPath != "/home/u/.local/share/iberdrola-cli/iberdrola.db" {
		t.Errorf("DataPath = %s", paths.DataPath)
	}
	if paths.CacheDir != "/home/u/.cache/iberdrola-cli" {
		t.Errorf("CacheDir = %s", paths.CacheDir)
	}
}

func TestResolvePathsWindowsFallback(t *testing.T) {
	paths, err := ResolvePathsFor("windows", envTable(t, map[string]string{
		"AppData":      `C:\Users\u\AppData\Roaming`,
		"LocalAppData": `C:\Users\u\AppData\Local`,
	}))
	if err != nil {
		t.Fatalf("ResolvePathsFor: %v", err)
	}
	if paths.ConfigPath != `C:\Users\u\AppData\Roaming\iberdrola-cli\config.toml` {
		t.Errorf("ConfigPath = %s", paths.ConfigPath)
	}
	if paths.SessionPath != `C:\Users\u\AppData\Roaming\iberdrola-cli\session` {
		t.Errorf("SessionPath = %s", paths.SessionPath)
	}
	if paths.DataPath != `C:\Users\u\AppData\Roaming\iberdrola-cli\iberdrola.db` {
		t.Errorf("DataPath = %s", paths.DataPath)
	}
	if paths.CacheDir != `C:\Users\u\AppData\Local\iberdrola-cli` {
		t.Errorf("CacheDir = %s", paths.CacheDir)
	}
}

func TestResolvePathsRejectsRelativeXDG(t *testing.T) {
	paths, err := ResolvePathsFor("linux", envTable(t, map[string]string{
		"XDG_CONFIG_HOME": "relative/path",
		"HOME":            "/home/u",
	}))
	if err != nil {
		t.Fatalf("ResolvePathsFor: %v", err)
	}
	if paths.ConfigPath != "/home/u/.config/iberdrola-cli/config.toml" {
		t.Errorf("ConfigPath = %s, want the HOME fallback because XDG is relative", paths.ConfigPath)
	}
}

func TestResolvePathsErrorWithNothingSetUnix(t *testing.T) {
	_, err := ResolvePathsFor("linux", envTable(t, nil))
	if err == nil {
		t.Fatal("want an error when XDG and HOME are unset")
	}
}

func TestResolvePathsErrorWithNothingSetWindows(t *testing.T) {
	_, err := ResolvePathsFor("windows", envTable(t, nil))
	if err == nil {
		t.Fatal("want an error when the XDG and Shell variables are unset")
	}
}

// POSIX skip: every permission test carries the same documented reason —
// Windows carries no POSIX mode bits, so a mode assertion cannot run there
// (docs/adr/0003-config-xdg.md).
func skipWindowsNoModeBits(t *testing.T) {
	t.Helper()
	switch runtime.GOOS {
	case "windows":
		t.Skip("Windows carries no POSIX mode bits: permission assertions cannot run (docs/adr/0003-config-xdg.md)")
	}
}

func TestEnsureDirsPermissions(t *testing.T) {
	skipWindowsNoModeBits(t)
	base := t.TempDir()
	paths, err := ResolvePathsFor("linux", envTable(t, map[string]string{
		"XDG_CONFIG_HOME": filepath.Join(base, "cfg"),
		"XDG_STATE_HOME":  filepath.Join(base, "st"),
		"XDG_DATA_HOME":   filepath.Join(base, "data"),
		"XDG_CACHE_HOME":  filepath.Join(base, "cache"),
	}))
	if err != nil {
		t.Fatalf("ResolvePathsFor: %v", err)
	}
	if err := paths.EnsureDirs(); err != nil {
		t.Fatalf("EnsureDirs: %v", err)
	}
	dirs := []string{
		filepath.Dir(paths.ConfigPath),
		filepath.Dir(paths.SessionPath),
		filepath.Dir(paths.DataPath),
		paths.CacheDir,
	}
	for _, dir := range dirs {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatalf("stat %s: %v", dir, err)
		}
		if perm := info.Mode().Perm(); perm != 0o700 {
			t.Errorf("directory %s has permissions %04o, want 0700", dir, perm)
		}
	}
}

// TestJoinForFollowsTheTargetSystem pins the separator rule without depending
// on the host: the CI caught this class of bug (resolving the Windows layout on
// macOS produced "C:\Users\u\AppData\Roaming/iberdrola-cli/config.toml"), and
// this test fails on any machine, including the Windows one where the other
// tests agreed by accident.
func TestJoinForFollowsTheTargetSystem(t *testing.T) {
	cases := []struct {
		goos string
		elem []string
		want string
	}{
		{"windows", []string{`C:\Users\u\AppData\Roaming`, "iberdrola-cli", "config.toml"}, `C:\Users\u\AppData\Roaming\iberdrola-cli\config.toml`},
		{"linux", []string{"/home/u/.config", "iberdrola-cli", "config.toml"}, "/home/u/.config/iberdrola-cli/config.toml"},
		{"darwin", []string{"/Users/u/.config", "iberdrola-cli"}, "/Users/u/.config/iberdrola-cli"},
	}
	for _, tc := range cases {
		if got := joinFor(tc.goos, tc.elem...); got != tc.want {
			t.Errorf("joinFor(%s, %v) = %q, want %q", tc.goos, tc.elem, got, tc.want)
		}
	}
}

// TestIsWindowsAbsoluteNeverAsksTheHost pins the other half: an injected goos
// must be judged by that system's rules, not the running machine's.
func TestIsWindowsAbsoluteNeverAsksTheHost(t *testing.T) {
	cases := map[string]bool{
		`C:\Users\u`:          true,
		`c:/Users/u`:          true,
		`\\server\share`:      true,
		`C:`:                  false,
		`Users\u`:             false,
		`/home/u`:             false,
		`C:\Users\u\relative`: true,
	}
	for dir, want := range cases {
		if got := isWindowsAbsolute(dir); got != want {
			t.Errorf("isWindowsAbsolute(%q) = %v, want %v", dir, got, want)
		}
	}
	if isBaseDir("windows", `Users\u`) {
		t.Error("a relative Windows base must be rejected for goos=windows")
	}
	if !isBaseDir("windows", `C:\Users\u`) {
		t.Error("an absolute Windows base must be accepted for goos=windows")
	}
}
