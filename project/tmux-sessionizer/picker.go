package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
)

func encode(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
func decode(s string) (string, error) {
	b, e := base64.RawURLEncoding.DecodeString(s)
	return string(b), e
}

func preview(enc string) error {
	p, e := decode(enc)
	if e != nil {
		return e
	}
	p, e = canonical(p)
	if e != nil {
		return e
	}
	fmt.Println(displayPath(p))
	git := exec.Command("git", "-C", p, "rev-parse", "--abbrev-ref", "HEAD")
	if b, e := git.Output(); e == nil {
		fmt.Printf("Branch: %s\n", strings.TrimSpace(string(b)))
	}
	fmt.Println()
	entries, e := os.ReadDir(p)
	if e != nil {
		return e
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for i, d := range entries {
		if i >= 80 {
			fmt.Println("…")
			break
		}
		suffix := ""
		if d.IsDir() {
			suffix = "/"
		}
		fmt.Println(d.Name() + suffix)
	}
	return nil
}
func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }
func pick() (string, string, error) {
	exe, e := os.Executable()
	if e != nil {
		return "", "", e
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	producer := exec.CommandContext(ctx, exe, "--list")
	input, e := producer.StdoutPipe()
	if e != nil {
		return "", "", e
	}
	producer.Stderr = os.Stderr
	if e = producer.Start(); e != nil {
		return "", "", e
	}
	f := exec.Command("fzf", "--read0", "--print0", "--delimiter=\t", "--with-nth=2..", "--nth=2..", "--no-sort", "--layout=reverse", "--expect=ctrl-e,ctrl-y", "--prompt=Project > ", "--header=Enter: shell · Ctrl-E: Neovim · Ctrl-Y: Yazi", "--preview", quote(exe)+" --preview {1}", "--preview-window=right,30%,wrap", "--color=fg:#c5c9c5,bg:#181616,fg+:#c5c9c5,bg+:#282727,preview-bg:#181616,border:#625e5a,header:#8ba4b0,prompt:#8ea4a2,pointer:#c4746e,marker:#8a9a7b,spinner:#c4b28a,info:#c4b28a")
	f.Stdin = input
	f.Stderr = os.Stderr
	out, e := f.Output()
	cancel()
	_ = input.Close()
	_ = producer.Wait()
	if e != nil {
		var ex *exec.ExitError
		if errors.As(e, &ex) && (ex.ExitCode() == 1 || ex.ExitCode() == 130) {
			return "", "", nil
		}
		return "", "", fmt.Errorf("fzf: %w", e)
	}
	parts := strings.Split(string(out), "\x00")
	if len(parts) < 2 {
		return "", "", nil
	}
	fields := strings.SplitN(parts[1], "\t", 2)
	p, e := decode(fields[0])
	return p, parts[0], e
}
