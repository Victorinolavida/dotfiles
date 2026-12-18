package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// POSIX cksum, for compatibility with sessions created by the old shell script.
func posixChecksum(b []byte) uint32 {
	var crc uint32
	update := func(x byte) {
		crc ^= uint32(x) << 24
		for i := 0; i < 8; i++ {
			if crc&0x80000000 != 0 {
				crc = (crc << 1) ^ 0x04c11db7
			} else {
				crc <<= 1
			}
		}
	}
	for _, x := range b {
		update(x)
	}
	for n := len(b); n > 0; n >>= 8 {
		update(byte(n))
	}
	return ^crc
}
func sessionName(path string) string {
	base := filepath.Base(path)
	var b strings.Builder
	for _, c := range []byte(base) {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' {
			b.WriteByte(c)
		} else {
			b.WriteByte('_')
		}
	}
	name := b.String()
	if name == "" {
		name = "project"
	}
	return fmt.Sprintf("%s-%d-%d", name, posixChecksum([]byte(path)), len(path))
}

func tmux(args ...string) *exec.Cmd { return exec.Command("tmux", args...) }
func output(args ...string) string {
	b, e := tmux(args...).Output()
	if e != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}
func activePaths() []string {
	raw := output("list-sessions", "-F", "#{session_name}\t#{session_path}")
	var paths []string
	for _, line := range strings.Split(raw, "\n") {
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			continue
		}
		p, e := canonical(parts[1])
		if e == nil && sessionName(p) == parts[0] {
			paths = append(paths, p)
		}
	}
	return paths
}

func selectProject(p, action, client string) error {
	p, e := canonical(p)
	if e != nil {
		return e
	}
	name := sessionName(p)
	if action == "ctrl-e" {
		if _, e = exec.LookPath("nvim"); e != nil {
			return errors.New("nvim is not installed")
		}
	}
	if action == "ctrl-y" {
		if _, e = exec.LookPath("yazi"); e != nil {
			return errors.New("yazi is not installed")
		}
	}
	if tmux("has-session", "-t", "="+name).Run() != nil {
		cmd := tmux("new-session", "-d", "-s", name, "-c", p)
		if b, e := cmd.CombinedOutput(); e != nil {
			return fmt.Errorf("create session: %s: %w", strings.TrimSpace(string(b)), e)
		}
	}
	if action != "" {
		app := "nvim"
		if action == "ctrl-y" {
			app = "yazi"
		}
		cmd := tmux("new-window", "-t", "="+name+":", "-c", p, app, ".")
		if b, e := cmd.CombinedOutput(); e != nil {
			return fmt.Errorf("open %s: %s: %w", app, strings.TrimSpace(string(b)), e)
		}
	}
	if e = saveHistory(p); e != nil {
		fmt.Fprintln(os.Stderr, "sessionizer: unable to save history:", e)
	}
	var cmd *exec.Cmd
	if client != "" {
		cmd = tmux("switch-client", "-c", client, "-t", "="+name)
	} else if os.Getenv("TMUX") != "" {
		cmd = tmux("switch-client", "-t", "="+name)
	} else {
		cmd = tmux("attach-session", "-t", "="+name)
	}
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
