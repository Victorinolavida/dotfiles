package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

func encode(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
func decode(s string) (string, error) {
	b, e := base64.RawURLEncoding.DecodeString(s)
	return string(b), e
}

// These use the terminal palette, so they follow the light and dark themes.
const (
	activeMarker = "\x1b[32m●\x1b[0m"
	recentMarker = "\x1b[33m○\x1b[0m"
)

func dim(s string) string  { return "\x1b[2m" + s + "\x1b[0m" }
func bold(s string) string { return "\x1b[1m" + s + "\x1b[0m" }
func blue(s string) string { return "\x1b[34m" + s + "\x1b[0m" }

func preview(enc string) error {
	p, e := decode(enc)
	if e != nil {
		return e
	}
	p, e = canonical(p)
	if e != nil {
		return e
	}
	fmt.Println(bold(printable(displayPath(p))))
	git := exec.Command("git", "-C", p, "rev-parse", "--abbrev-ref", "HEAD")
	if b, e := git.Output(); e == nil {
		fmt.Println(dim("Branch: ") + strings.TrimSpace(string(b)))
	}
	fmt.Println()
	entries, e := os.ReadDir(p)
	if e != nil {
		return e
	}
	// Folders first, then files, both by name.
	sort.Slice(entries, func(i, j int) bool {
		if a, b := entries[i].IsDir(), entries[j].IsDir(); a != b {
			return a
		}
		return entries[i].Name() < entries[j].Name()
	})
	for i, d := range entries {
		if i >= 80 {
			fmt.Println(dim(fmt.Sprintf("… %d more", len(entries)-i)))
			break
		}
		name := printable(d.Name())
		if d.IsDir() {
			name = blue(name + "/")
		}
		fmt.Println(name)
	}
	return nil
}
func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }

const darkColors = "--color=fg:#c5c9c5,bg:#181616,fg+:#c5c9c5,bg+:#282727,preview-bg:#181616,border:#6b6662,header:#8ba4b0,prompt:#8ea4a2,pointer:#c4746e,marker:#8a9a7b,spinner:#c4b28a,info:#c4b28a"
const lightColors = "--color=light,fg:#545464,bg:#f2ecbc,hl:#5a6f3f,fg+:#43436c,bg+:#e7dba0,hl+:#516439,border:#85847b,header:#4d699b,prompt:#506e69,pointer:#bd3649,marker:#69814a,spinner:#6f6a3b,info:#6f6a3b,preview-fg:#545464,preview-bg:#f2ecbc,gutter:#f2ecbc"

// pickerColors follows the mode saved by term-theme; dark is the default.
func pickerColors() string {
	mode, _ := os.ReadFile(filepath.Join(home(), ".local", "state", "term-theme", "mode"))
	if strings.TrimSpace(string(mode)) == "light" {
		return lightColors
	}
	return darkColors
}

// fzfResult is the output of fzf run with --print0, --print-query and --expect.
type fzfResult struct {
	query, key, record string
	canceled           bool
}

func parseFzf(out string) fzfResult {
	parts := strings.Split(out, "\x00")
	var r fzfResult
	for i, field := range []*string{&r.query, &r.key, &r.record} {
		if i < len(parts) {
			*field = parts[i]
		}
	}
	return r
}

func runFzf(input io.Reader, args ...string) (fzfResult, error) {
	f := exec.Command("fzf", append([]string{"--print0", "--print-query", "--layout=reverse", pickerColors()}, args...)...)
	f.Stdin = input
	f.Stderr = os.Stderr
	out, e := f.Output()
	if e != nil {
		var ex *exec.ExitError
		if !errors.As(e, &ex) || (ex.ExitCode() != 1 && ex.ExitCode() != 130) {
			return fzfResult{}, fmt.Errorf("fzf: %w", e)
		}
		if ex.ExitCode() == 130 {
			return fzfResult{canceled: true}, nil
		}
		// Exit code 1 means nothing matched; the query and key are still printed.
	}
	return parseFzf(string(out)), nil
}

// pick returns the chosen folder and the key that selected it. Canceling the
// new-folder prompt returns to the picker with the same query.
func pick() (string, string, error) {
	query := ""
	for {
		r, e := pickExisting(query)
		if e != nil || r.canceled {
			return "", "", e
		}
		selected := ""
		if r.record != "" {
			if selected, e = decode(strings.SplitN(r.record, "\t", 2)[0]); e != nil {
				return "", "", e
			}
		}
		if r.key != "ctrl-n" {
			return selected, r.key, nil
		}
		parent, name := selected, ""
		if parent == "" {
			// Nothing matched: offer the typed text as a folder in the first root.
			if parent, e = firstRoot(); e != nil {
				return "", "", e
			}
			name = r.query
		}
		p, key, e := promptNewFolder(folderPrefix(parent) + name)
		if e != nil || p != "" {
			return p, key, e
		}
		query = r.query
	}
}

func pickExisting(query string) (fzfResult, error) {
	exe, e := os.Executable()
	if e != nil {
		return fzfResult{}, e
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	producer := exec.CommandContext(ctx, exe, "--list")
	input, e := producer.StdoutPipe()
	if e != nil {
		return fzfResult{}, e
	}
	producer.Stderr = os.Stderr
	if e = producer.Start(); e != nil {
		return fzfResult{}, e
	}
	header := "Enter: shell · Ctrl-E: Neovim · Ctrl-Y: Yazi · Ctrl-N: new folder\n" + activeMarker + " open session  " + recentMarker + " recent"
	r, e := runFzf(input,
		"--read0", "--ansi", "--delimiter=\t", "--tabstop=1",
		// --nth counts the fields left by --with-nth: match the name, then the path.
		"--with-nth=2..", "--nth=1,2", "--no-sort",
		"--expect=ctrl-e,ctrl-y,ctrl-n", "--query="+query,
		"--prompt=Project > ", "--header="+header,
		"--preview", quote(exe)+" --preview {1}",
		// The threshold is the preview's own width: 30 is 30% of 100 columns.
		// Narrower terminals get the preview below, to keep the paths visible.
		"--preview-window=right,30%,wrap,border-left,<30(down,35%,wrap,border-top)")
	cancel()
	_ = input.Close()
	_ = producer.Wait()
	return r, e
}

// promptNewFolder uses an empty fzf list to edit the full path of the folder.
// It asks again when the folder cannot be created and returns an empty path
// when canceled.
func promptNewFolder(path string) (string, string, error) {
	header := "Enter: create and open · Ctrl-D: delete last folder · Ctrl-E: Neovim · Ctrl-Y: Yazi · Esc: back"
	problem := ""
	for {
		// --filepath-word makes the word action stop at path separators.
		r, e := runFzf(strings.NewReader(""), "--disabled", "--no-info", "--filepath-word", "--bind=ctrl-d:backward-kill-word", "--expect=ctrl-e,ctrl-y", "--query="+path, "--prompt=New folder > ", "--header="+header+problem)
		if e != nil || r.canceled {
			return "", "", e
		}
		p, e := createFolder(r.query)
		if e == nil {
			return p, r.key, nil
		}
		path, problem = r.query, "\nError: "+e.Error()
	}
}
