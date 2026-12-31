package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

func run() error {
	args := os.Args[1:]
	if len(args) > 0 {
		switch args[0] {
		case "--list":
			return list()
		case "--preview":
			if len(args) != 2 {
				return errors.New("--preview requires a path")
			}
			return preview(args[1])
		case "--pick-to":
			if len(args) != 2 {
				return errors.New("--pick-to requires a file")
			}
			p, a, e := pick()
			if e != nil {
				return e
			}
			if p == "" {
				return nil
			}
			return os.WriteFile(args[1], []byte(encode(p)+"\n"+a), 0600)
		}
	}
	client := ""
	if len(args) >= 2 && args[0] == "--client" {
		client = args[1]
		args = args[2:]
	}
	if len(args) > 1 {
		return errors.New("usage: tmux-sessionizer [directory]")
	}
	if len(args) == 1 {
		return selectProject(args[0], "", client)
	}
	if _, e := exec.LookPath("fzf"); e != nil {
		return errors.New("fzf is required")
	}
	if client == "" && os.Getenv("TMUX") != "" {
		client = output("display-message", "-p", "#{client_name}")
	}
	var p, a string
	var e error
	if client != "" {
		f, err := os.CreateTemp("", "tmux-sessionizer-*")
		if err != nil {
			return err
		}
		path := f.Name()
		f.Close()
		defer os.Remove(path)
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		cmd := tmux("display-popup", "-E", "-w", "85%", "-h", "85%", "-t", client, quote(exe)+" --pick-to "+quote(path))
		cmd.Stderr = os.Stderr
		if err = cmd.Run(); err != nil {
			return fmt.Errorf("popup: %w", err)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if len(b) == 0 {
			return nil
		}
		parts := strings.SplitN(string(b), "\n", 2)
		p, err = decode(parts[0])
		if err != nil {
			return err
		}
		if len(parts) > 1 {
			a = parts[1]
		}
	} else {
		p, a, e = pick()
		if e != nil {
			return e
		}
	}
	if p == "" {
		return nil
	}
	return selectProject(p, a, client)
}

func main() {
	if e := run(); e != nil && !errors.Is(e, io.EOF) {
		fmt.Fprintln(os.Stderr, "tmux-sessionizer:", e)
		os.Exit(1)
	}
}
