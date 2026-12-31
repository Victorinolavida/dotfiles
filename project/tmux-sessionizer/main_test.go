package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestChecksumMatchesExistingShellSessionNames(t *testing.T) {
	for _, path := range []string{"/tmp/my project", "/tmp/a.b", "/tmp/café"} {
		cmd := exec.Command("cksum")
		cmd.Stdin = strings.NewReader(path)
		output, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		fields := strings.Fields(string(output))
		want, err := strconv.ParseUint(fields[0], 10, 32)
		if err != nil {
			t.Fatal(err)
		}
		if got := posixChecksum([]byte(path)); uint64(got) != want {
			t.Fatalf("checksum %q: got %d want %d", path, got, want)
		}
	}
}
func TestDiscoverRespectsRootsAndBothIgnoreLists(t *testing.T) {
	root := t.TempDir()
	root, _ = canonical(root)
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	t.Setenv("PATH", t.TempDir())
	for _, p := range []string{"project/nested", "other", ".git/objects", "__pycache__/compiled", "private/secret", ".hidden/secret"} {
		if err := os.MkdirAll(filepath.Join(root, p), 0755); err != nil {
			t.Fatal(err)
		}
	}
	outside := t.TempDir()
	if err := saveHistory(outside); err != nil {
		t.Fatal(err)
	}
	if err := saveHistory(filepath.Join(root, "private", "secret")); err != nil {
		t.Fatal(err)
	}
	if err := saveHistory(filepath.Join(root, "other")); err != nil {
		t.Fatal(err)
	}
	var got []string
	discover(config{Roots: []string{root}, Exclude: []string{"private"}, IncludeHidden: true}, func(p string, _ folderKind) bool { got = append(got, p); return true })
	want := []string{filepath.Join(root, "other"), root, filepath.Join(root, ".hidden"), filepath.Join(root, ".hidden", "secret"), filepath.Join(root, "project"), filepath.Join(root, "project", "nested")}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}
func TestSelectProjectCreatesSession(t *testing.T) {
	bin := t.TempDir()
	state := t.TempDir()
	root := filepath.Join(t.TempDir(), "project with spaces")
	if e := os.Mkdir(root, 0755); e != nil {
		t.Fatal(e)
	}
	root, _ = canonical(root)
	log := filepath.Join(state, "calls")
	fake := filepath.Join(bin, "tmux")
	script := fmt.Sprintf("#!/bin/sh\nprintf '%%s\\n' \"$*\" >> %q\nif [ \"$1\" = has-session ]; then exit 1; fi\n", log)
	if e := os.WriteFile(fake, []byte(script), 0755); e != nil {
		t.Fatal(e)
	}
	t.Setenv("PATH", bin)
	t.Setenv("XDG_STATE_HOME", state)
	t.Setenv("TMUX", "")
	if e := selectProject(root, "", "client-test"); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(log)
	if e != nil {
		t.Fatal(e)
	}
	calls := string(b)
	if !strings.Contains(calls, "new-session -d -s ") || !strings.Contains(calls, "-c "+root) || !strings.Contains(calls, "switch-client -c client-test") {
		t.Fatal(calls)
	}
	if got := history(); len(got) != 1 || got[0] != root {
		t.Fatalf("history: %v", got)
	}
}

func TestExistingSessionOpensRequestedAppInNewWindow(t *testing.T) {
	bin := t.TempDir()
	state := t.TempDir()
	root := t.TempDir()
	root, _ = canonical(root)
	log := filepath.Join(state, "calls")
	fake := filepath.Join(bin, "tmux")
	script := fmt.Sprintf("#!/bin/sh\nprintf '%%s\\n' \"$*\" >> %q\nexit 0\n", log)
	if e := os.WriteFile(fake, []byte(script), 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(bin, "yazi"), []byte("#!/bin/sh\n"), 0755); e != nil {
		t.Fatal(e)
	}
	t.Setenv("PATH", bin)
	t.Setenv("XDG_STATE_HOME", state)
	if e := selectProject(root, "ctrl-y", "client-test"); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(log)
	if e != nil {
		t.Fatal(e)
	}
	calls := string(b)
	if strings.Contains(calls, "new-session") || !strings.Contains(calls, "new-window -t ="+sessionName(root)+": -c "+root+" yazi .") || !strings.Contains(calls, "switch-client -c client-test") {
		t.Fatal(calls)
	}
}

func TestDiscoveryMaxDepthAppliesToHistoryAndOverlappingRoots(t *testing.T) {
	root := t.TempDir()
	root, _ = canonical(root)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("PATH", t.TempDir())
	deep := filepath.Join(root, "one", "two", "three", "four")
	if err := os.MkdirAll(deep, 0755); err != nil {
		t.Fatal(err)
	}
	if err := saveHistory(deep); err != nil {
		t.Fatal(err)
	}
	var got []string
	discover(config{Roots: []string{root}, MaxDepth: 3}, func(p string, _ folderKind) bool { got = append(got, p); return true })
	want := []string{root, filepath.Join(root, "one"), filepath.Join(root, "one", "two"), filepath.Join(root, "one", "two", "three")}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
	got = nil
	discover(config{Roots: []string{root, filepath.Join(root, "one")}, MaxDepth: 3}, func(p string, _ folderKind) bool { got = append(got, p); return true })
	if len(got) == 0 || got[0] != deep {
		t.Fatalf("nested root should allow recent project: %v", got)
	}
	got = nil
	discover(config{Roots: []string{root}}, func(p string, _ folderKind) bool { got = append(got, p); return true })
	if len(got) == 0 || got[0] != deep {
		t.Fatalf("zero depth should be unlimited: %v", got)
	}
}

func TestCreateFolder(t *testing.T) {
	h, _ := canonical(t.TempDir())
	t.Setenv("HOME", h)
	for path, want := range map[string]string{
		"~/app":                         "app",
		"~/app/":                        "app",
		" ~/my app ":                    "my app",
		"~/client/api":                  "client/api",
		"~":                             ".",
		folderPrefix(h) + "x":           "x",
		filepath.Join(h, "abs", "path"): "abs/path",
	} {
		for i := 0; i < 2; i++ { // The second call opens the existing folder.
			got, err := createFolder(path)
			if err != nil || got != filepath.Join(h, want) {
				t.Fatalf("create %q: got %q, %v", path, got, err)
			}
		}
	}
	if err := os.WriteFile(filepath.Join(h, "file"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"", "  ", ".", "app", "../app", "~app", "~/file", "~/file/app"} {
		if got, err := createFolder(path); err == nil {
			t.Fatalf("create %q should fail, got %q", path, got)
		}
	}
}

func TestFolderPrefix(t *testing.T) {
	t.Setenv("HOME", "/home/me")
	for path, want := range map[string]string{"/": "/", "/home/me": "~/", "/home/me/dev": "~/dev/", "/opt/x": "/opt/x/"} {
		if got := folderPrefix(path); got != want {
			t.Fatalf("prefix %q: got %q want %q", path, got, want)
		}
	}
}

func TestParseFzf(t *testing.T) {
	for out, want := range map[string]fzfResult{
		"":                                 {},
		"zzz\x00ctrl-n\x00":                {query: "zzz", key: "ctrl-n"},
		"foo\x00\x00L3RtcA\ttmp\t/tmp\x00": {query: "foo", record: "L3RtcA\ttmp\t/tmp"},
	} {
		if got := parseFzf(out); got != want {
			t.Fatalf("parse %q: got %+v want %+v", out, got, want)
		}
	}
}

func TestPickerColorsFollowTermTheme(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	if pickerColors() != darkColors {
		t.Fatal("dark must be the default")
	}
	dir := filepath.Join(h, ".local", "state", "term-theme")
	if e := os.MkdirAll(dir, 0o755); e != nil {
		t.Fatal(e)
	}
	for mode, want := range map[string]string{"light": lightColors, "dark": darkColors} {
		if e := os.WriteFile(filepath.Join(dir, "mode"), []byte(mode+"\n"), 0o644); e != nil {
			t.Fatal(e)
		}
		if pickerColors() != want {
			t.Fatalf("wrong colors for %s", mode)
		}
	}
}

func TestDiscoverReportsRecentFolders(t *testing.T) {
	root, _ := canonical(t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("PATH", t.TempDir())
	recent := filepath.Join(root, "recent")
	if e := os.Mkdir(recent, 0o755); e != nil {
		t.Fatal(e)
	}
	if e := saveHistory(recent); e != nil {
		t.Fatal(e)
	}
	got := map[string]folderKind{}
	discover(config{Roots: []string{root}}, func(p string, kind folderKind) bool { got[p] = kind; return true })
	want := map[string]folderKind{recent: recentFolder, root: plainFolder}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestFormatRowAlignsColumns(t *testing.T) {
	t.Setenv("HOME", "/home/me")
	long := strings.Repeat("x", nameWidth+5)
	for path, name := range map[string]string{
		"/home/me/dev/app":        "app",
		"/home/me/dev/café":       "café",
		"/home/me/dev/" + long:    long[:nameWidth-1] + "…",
		"/home/me/a\tb\n\x1b[31m": "a?b??[31m",
	} {
		fields := strings.Split(formatRow(path, plainFolder), "\t")
		if len(fields) != 3 {
			t.Fatalf("%q: got %d fields", path, len(fields))
		}
		if got, e := decode(fields[0]); e != nil || got != path {
			t.Fatalf("%q: decoded %q, %v", path, got, e)
		}
		if n := len([]rune(fields[1])); n != nameWidth+2 || strings.TrimSpace(fields[1]) != name {
			t.Fatalf("%q: bad name column %q", path, fields[1])
		}
		if want := dim(printable(displayPath(path))); fields[2] != want {
			t.Fatalf("%q: got path %q want %q", path, fields[2], want)
		}
	}
}
