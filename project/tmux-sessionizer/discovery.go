package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// discover streams configured roots, prioritizing known sessions and recent paths.
func discover(c config, emit func(string) bool) {
	excluded := map[string]bool{}
	for _, name := range append(append([]string{}, defaultExcludes...), c.Exclude...) {
		excluded[name] = true
	}
	var roots []string
	for _, root := range c.Roots {
		p, err := canonical(root)
		if err != nil {
			fmt.Fprintf(os.Stderr, "sessionizer: skipping root %s: %v\n", root, err)
			continue
		}
		roots = append(roots, p)
	}
	// History and active sessions must obey the same roots and ignore rules.
	allowed := func(p string) bool {
		for _, root := range roots {
			rel, err := filepath.Rel(root, p)
			if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
				continue
			}
			valid := true
			if rel != "." {
				parts := strings.Split(rel, string(os.PathSeparator))
				if c.MaxDepth > 0 && len(parts) > c.MaxDepth {
					continue
				}
				for _, part := range parts {
					if excluded[part] || (!c.IncludeHidden && strings.HasPrefix(part, ".")) {
						valid = false
						break
					}
				}
			}
			if valid {
				return true
			}
		}
		return false
	}
	seen := map[string]bool{}
	add := func(p string) bool {
		p, err := canonical(p)
		if err != nil || seen[p] || !allowed(p) {
			return true
		}
		seen[p] = true
		return emit(p)
	}
	for _, p := range append(activePaths(), history()...) {
		if !add(p) {
			return
		}
	}
	for _, root := range roots {
		stopped := false
		_ = filepath.WalkDir(root, func(p string, entry fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if !entry.IsDir() {
				return nil
			}
			if p != root && (excluded[entry.Name()] || (!c.IncludeHidden && strings.HasPrefix(entry.Name(), "."))) {
				return filepath.SkipDir
			}
			if !add(p) {
				stopped = true
				return fs.SkipAll
			}
			if p != root && c.MaxDepth > 0 {
				rel, err := filepath.Rel(root, p)
				if err == nil && len(strings.Split(rel, string(os.PathSeparator))) >= c.MaxDepth {
					return filepath.SkipDir
				}
			}
			return nil
		})
		if stopped {
			return
		}
	}
}

func displayPath(p string) string {
	if h := home(); p == h {
		return "~"
	} else if strings.HasPrefix(p, h+string(os.PathSeparator)) {
		return "~" + p[len(h):]
	}
	return p
}
func list() error {
	c, err := loadConfig()
	if err != nil {
		return err
	}
	w := bufio.NewWriter(os.Stdout)
	discover(c, func(p string) bool {
		_, err := fmt.Fprintf(w, "%s\t%s\t%s\x00", encode(p), filepath.Base(p), displayPath(p))
		if err == nil {
			err = w.Flush()
		}
		return err == nil
	})
	return nil
}
