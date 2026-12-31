package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type config struct {
	Roots         []string `json:"roots"`
	Exclude       []string `json:"exclude"`
	IncludeHidden bool     `json:"include_hidden"`
	MaxDepth      int      `json:"max_depth"`
}

var defaults = config{Roots: []string{"~/Development", "~/Documents"}, Exclude: []string{}}

// Built-in directory exclusions apply in addition to the user-configured list.
var defaultExcludes = []string{".git", ".hg", ".svn", "node_modules", "__pycache__", ".venv", "venv", "target", "dist", "build", ".cache"}

func configDir() string {
	if p := os.Getenv("XDG_CONFIG_HOME"); p != "" {
		return p
	}
	return filepath.Join(home(), ".config")
}
func stateDir() string {
	if p := os.Getenv("XDG_STATE_HOME"); p != "" {
		return p
	}
	return filepath.Join(home(), ".local", "state")
}
func home() string { h, _ := os.UserHomeDir(); return h }
func expand(p string) string {
	if p == "~" {
		return home()
	}
	if strings.HasPrefix(p, "~/") {
		return filepath.Join(home(), p[2:])
	}
	return p
}
func loadConfig() (config, error) {
	c := defaults
	b, e := os.ReadFile(filepath.Join(configDir(), "tmux-sessionizer", "config.json"))
	if errors.Is(e, os.ErrNotExist) {
		return c, nil
	}
	if e != nil {
		return c, e
	}
	if e = json.Unmarshal(b, &c); e != nil {
		return c, fmt.Errorf("invalid config: %w", e)
	}
	if c.MaxDepth < 0 {
		return c, errors.New("max_depth must be zero or greater")
	}
	return c, nil
}
func canonical(p string) (string, error) {
	p = expand(p)
	a, e := filepath.Abs(p)
	if e != nil {
		return "", e
	}
	a, e = filepath.EvalSymlinks(a)
	if e != nil {
		return "", e
	}
	s, e := os.Stat(a)
	if e != nil {
		return "", e
	}
	if !s.IsDir() {
		return "", fmt.Errorf("not a directory: %s", a)
	}
	return a, nil
}

// firstRoot returns the first configured root that exists.
func firstRoot() (string, error) {
	c, e := loadConfig()
	if e != nil {
		return "", e
	}
	for _, root := range c.Roots {
		if p, e := canonical(root); e == nil {
			return p, nil
		}
	}
	return "", errors.New("no configured root exists")
}

// folderPrefix returns p as shown to the user, ready to append a name.
func folderPrefix(p string) string {
	return strings.TrimSuffix(displayPath(p), "/") + "/"
}

// createFolder makes path and any missing parents. An existing folder is
// returned as is, so asking for one twice just opens it.
func createFolder(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path != "~" && !strings.HasPrefix(path, "~/") && !filepath.IsAbs(path) {
		return "", errors.New("the path must start with ~/ or /")
	}
	p := filepath.Clean(expand(path))
	if e := os.MkdirAll(p, 0755); e != nil {
		return "", e
	}
	return canonical(p)
}
