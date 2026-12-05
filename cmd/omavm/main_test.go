package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KitsuneForgering/OmaVM/internal/backend/machine/qemu"
)

func TestReadOnlyCommands(t *testing.T) {
	tests := []struct {
		cmd  string
		args []string
		want bool
	}{
		{"list", []string{"--json"}, true},
		{"status", []string{"vm", "--json"}, true},
		{"integration", []string{"vm"}, true},
		{"snapshot", []string{"list", "vm"}, true},
		{"snapshot", []string{"create", "vm", "--label", "x"}, false},
		{"apps", []string{"box", "--json"}, true},
		{"apps", []string{"box", "--export", "/usr/share/applications/a.desktop"}, false},
		{"apps", []string{"box", "--unexport=/x.desktop"}, false},
		{"settings", []string{"vm"}, true},
		{"settings", []string{"vm", "--cpus", "4"}, false},
		{"start", []string{"vm"}, false},
		{"rm", []string{"vm"}, false},
	}
	for _, tt := range tests {
		if got := readOnly(tt.cmd, tt.args); got != tt.want {
			t.Errorf("readOnly(%q, %q) = %t, want %t", tt.cmd, tt.args, got, tt.want)
		}
	}
}

// Regression: a Machine opened from the app launcher failed silently.
func TestNotifyErrorSendsDesktopNotification(t *testing.T) {
	bin := t.TempDir()
	log := filepath.Join(t.TempDir(), "args")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + log + "\n"
	if err := os.WriteFile(filepath.Join(bin, "notify-send"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	notifyError(errors.New("start kernels: installation media missing"))
	got, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "start kernels: installation media missing") {
		t.Fatalf("notification did not carry the error: %s", got)
	}
}

func TestNotifyErrorWithoutNotifySendIsSilent(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	notifyError(errors.New("x"))
}

var update = flag.Bool("update", false, "rewrite the golden files in testdata")

// The JSON the CLI prints is a contract: the GUI, the Omarchy bar plugin
// and agents parse it. A change to it must be a decision, visible as a
// golden file diff, never a side effect of renaming a Go field.
func TestJSONContract(t *testing.T) {
	withTestRegistry(t)

	for golden, args := range map[string][]string{
		"list.golden.json":          {"list", "--json"},
		"list-status.golden.json":   {"list", "--status", "--json"},
		"status.golden.json":        {"status", "Desktop Fedora", "--json"},
		"snapshot-list.golden.json": {"snapshot", "list", "Desktop Fedora", "--json"},
		"settings.golden.json":      {"settings", "dev", "--json"},
	} {
		t.Run(golden, func(t *testing.T) {
			got := captureStdout(t, func() error { return run(args) })
			path := filepath.Join("testdata", golden)
			if *update {
				if err := os.WriteFile(path, got, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("%v (run go test ./cmd/omavm -update to create it)", err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("omavm %s changed its JSON:\n got: %s\nwant: %s", strings.Join(args, " "), got, want)
			}
		})
	}
}

// withTestRegistry points OmaVM at a copy of testdata/environments.json,
// with no container engine and no QEMU: every status is decided without
// touching the host.
func withTestRegistry(t *testing.T) {
	t.Helper()
	// A nearly full /tmp would add a "warning" to every Machine's status.
	freeSpace := qemu.FreeSpace
	qemu.FreeSpace = func(string) (uint64, bool) { return 1 << 40, true }
	t.Cleanup(func() { qemu.FreeSpace = freeSpace })
	registry, err := os.ReadFile(filepath.Join("testdata", "environments.json"))
	if err != nil {
		t.Fatal(err)
	}
	state := t.TempDir()
	if err := os.MkdirAll(filepath.Join(state, "omavm"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(state, "omavm", "environments.json"), registry, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_STATE_HOME", state)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("PATH", t.TempDir())
	t.Setenv("DBX_CONTAINER_MANAGER", "")
}

// Regression: --shared-writable=false made the shared folder writable,
// the opposite of what it says.
func TestSharedFolderModeFlags(t *testing.T) {
	withTestRegistry(t)
	for _, tc := range []struct {
		flag     string
		readOnly bool
	}{
		{"--shared-read-only", true},
		{"--shared-writable", false},
		{"--shared-writable=false", true},
		{"--shared-read-only=false", false},
		{"--shared-writable=true", false},
	} {
		out := captureStdout(t, func() error { return run([]string{"settings", "Desktop Fedora", tc.flag, "--json"}) })
		var settings struct {
			ReadOnly bool `json:"shared_read_only"`
		}
		if err := json.Unmarshal(out, &settings); err != nil {
			t.Fatal(err)
		}
		if settings.ReadOnly != tc.readOnly {
			t.Errorf("%s: read-only = %t, want %t", tc.flag, settings.ReadOnly, tc.readOnly)
		}
	}
}

func captureStdout(t *testing.T, fn func() error) []byte {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	runErr := fn()
	os.Stdout = stdout
	w.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if runErr != nil {
		t.Fatal(runErr)
	}
	return out
}

// A release build reports the version it was stamped with, and version
// answers before the store or a backend is set up.
func TestVersion(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", "/nonexistent/omavm-version-test")
	saved := version
	version = "1.2.3"
	t.Cleanup(func() { version = saved })
	for _, arg := range []string{"version", "--version"} {
		if out := string(captureStdout(t, func() error { return run([]string{arg}) })); out != "omavm 1.2.3\n" {
			t.Errorf("%s printed %q", arg, out)
		}
	}
}

func TestTheCommandRunInAnEnvironmentIsNotLogged(t *testing.T) {
	for _, cmd := range []string{"exec", "ssh"} {
		got := strings.Join(loggedArgs(cmd, []string{"dev", "--", "env", "API_TOKEN=s3cr3t"}), " ")
		if got != "dev" {
			t.Fatalf("%s logs %q, want only the environment's name", cmd, got)
		}
	}
	if got := loggedArgs("ssh", []string{"--user", "root", "vm"}); len(got) != 0 {
		t.Fatalf("flag-first ssh logs %q", got)
	}
	if got := loggedArgs("start", []string{"vm", "--ephemeral"}); len(got) != 2 {
		t.Fatalf("other commands keep their arguments, got %q", got)
	}
}

// Ctrl+C during a snapshot is honored, but only once the snapshot is
// recorded (without the hold, this test binary dies here).
func TestInterruptedSnapshot(t *testing.T) {
	withTestRegistry(t)
	bin := t.TempDir()
	script := "#!/bin/sh\n" +
		"case \"$1\" in\n" +
		"snapshot) kill -INT $PPID; /bin/sleep 0.2 ;;\n" +
		"create) : > \"$4\" ;;\n" +
		"esac\n"
	if err := os.WriteFile(filepath.Join(bin, "qemu-img"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	iso := filepath.Join(bin, "x.iso")
	if err := os.WriteFile(iso, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"create", "--name", "vm", "--kind", "machine", "--image", iso}); err != nil {
		t.Fatal(err)
	}
	err := run([]string{"snapshot", "create", "vm", "--label", "Before upgrade"})
	if code := exitCodeFor("snapshot", err); code != 130 {
		t.Fatalf("exit code %d, error %v", code, err)
	}
	out := captureStdout(t, func() error { return run([]string{"snapshot", "list", "vm"}) })
	if !strings.Contains(string(out), "Before upgrade") {
		t.Fatalf("snapshot not recorded: %q", out)
	}
}
