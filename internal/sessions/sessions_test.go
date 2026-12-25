package sessions

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLoadSessionsFromPathsDiscoversSyscCompositorWaylandEntry(t *testing.T) {
	waylandDir := filepath.Join(t.TempDir(), "wayland-sessions")
	if err := os.MkdirAll(waylandDir, 0o755); err != nil {
		t.Fatal(err)
	}

	entryPath := filepath.Join(waylandDir, "sysc-compositor.desktop")
	execLine := "/usr/local/bin/sysc-compositor -c /home/nomadx/.config/sysc-compositor/config.kdl"
	entry := "[Desktop Entry]\nName=sysc-compositor\nExec=" + execLine + "\nType=Application\n"
	if err := os.WriteFile(entryPath, []byte(entry), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := loadSessionsFromPaths([]string{waylandDir})
	if err != nil {
		t.Fatalf("loadSessionsFromPaths(): %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("session count = %d, want 1", len(got))
	}

	want := Session{
		Name: "sysc-compositor",
		Exec: execLine,
		Type: "Wayland",
		Path: entryPath,
	}
	if got[0] != want {
		t.Errorf("session = %#v, want %#v", got[0], want)
	}
}

func TestLoadSessionsFromPathsSkipsUnavailableEntries(t *testing.T) {
	binDir := t.TempDir()
	installed := filepath.Join(binDir, "installed")
	if err := os.WriteFile(installed, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	notExecutable := filepath.Join(binDir, "not-executable")
	if err := os.WriteFile(notExecutable, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir)

	const entry = "[Desktop Entry]\nName=Test\nExec=test-session\n"
	tests := []struct {
		name  string
		entry string
		want  bool
	}{
		{"no optional keys", entry, true},
		{"TryExec in PATH", entry + "TryExec=installed\n", true},
		{"TryExec missing from PATH", entry + "TryExec=missing\n", false},
		{"TryExec in PATH but not executable", entry + "TryExec=not-executable\n", false},
		{"TryExec absolute", entry + "TryExec=" + installed + "\n", true},
		{"TryExec absolute but missing", entry + "TryExec=" + installed + "-missing\n", false},
		{"TryExec absolute but not executable", entry + "TryExec=" + notExecutable + "\n", false},
		{"TryExec empty", entry + "TryExec=\n", true},
		{"spaces around the equals sign", entry + "TryExec = missing\n", false},
		{"commented TryExec", entry + "#TryExec=missing\n", true},
		{"Hidden true", entry + "Hidden=true\n", false},
		{"Hidden false", entry + "Hidden=false\n", true},
		{"NoDisplay true", entry + "NoDisplay=true\n", false},
		{"NoDisplay false", entry + "NoDisplay=false\n", true},
		{"keys of another group", entry + "[Desktop Action other]\nName=Other\nExec=other\nTryExec=missing\nHidden=true\nNoDisplay=true\n", true},
		{"no group header", "Name=Test\nExec=test-session\n", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "test.desktop")
			if err := os.WriteFile(path, []byte(tt.entry), 0o644); err != nil {
				t.Fatal(err)
			}

			got, err := loadSessionsFromPaths([]string{dir})
			if err != nil {
				t.Fatalf("loadSessionsFromPaths(): %v", err)
			}
			var want []Session
			if tt.want {
				want = []Session{{Name: "Test", Exec: "test-session", Type: "Wayland", Path: path}}
			}
			if !slices.Equal(got, want) {
				t.Errorf("sessions = %#v, want %#v", got, want)
			}
		})
	}
}

func TestLoadSessionsFromPathsWithoutPATH(t *testing.T) {
	t.Setenv("PATH", "")
	dir := t.TempDir()
	for name, tryExec := range map[string]string{"bare": "unknown", "absolute": filepath.Join(dir, "missing")} {
		entry := "[Desktop Entry]\nName=" + name + "\nExec=test-session\nTryExec=" + tryExec + "\n"
		if err := os.WriteFile(filepath.Join(dir, name+".desktop"), []byte(entry), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got, err := loadSessionsFromPaths([]string{dir})
	if err != nil {
		t.Fatalf("loadSessionsFromPaths(): %v", err)
	}
	if len(got) != 1 || got[0].Name != "bare" {
		t.Errorf("sessions = %#v, want only the entry with a bare TryExec name", got)
	}
}
