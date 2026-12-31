package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// folderKind tells why a folder is listed.
type folderKind int

const (
	plainFolder folderKind = iota
	recentFolder
	activeFolder
)

// discover streams configured roots, prioritizing known sessions and recent paths.
func discover(c config, emit func(string, folderKind) bool) {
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
	add := func(p string, kind folderKind) bool {
		p, err := canonical(p)
		if err != nil || seen[p] || !allowed(p) {
			return true
		}
		seen[p] = true
		return emit(p, kind)
	}
	for _, p := range activePaths() {
		if !add(p, activeFolder) {
			return
		}
	}
	for _, p := range history() {
		if !add(p, recentFolder) {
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
			if !add(p, plainFolder) {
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

// nameWidth is fixed because rows are streamed before every name is known.
const nameWidth = 30

// printable replaces control characters, which could break a row or inject
// terminal escapes now that fzf interprets ANSI codes.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '?'
		}
		return r
	}, s)
}

// column pads or shortens s to exactly width characters.
func column(s string, width int) string {
	r := []rune(s)
	if len(r) > width {
		return string(r[:width-1]) + "…"
	}
	return s + strings.Repeat(" ", width-len(r))
}

// formatRow renders a picker row: encoded path, marker and name, full path.
// The path keeps the whole name, so shortened names can still be searched.
func formatRow(p string, kind folderKind) string {
	marker := " "
	switch kind {
	case activeFolder:
		marker = activeMarker
	case recentFolder:
		marker = recentMarker
	}
	name := column(printable(filepath.Base(p)), nameWidth)
	return fmt.Sprintf("%s\t%s %s\t%s", encode(p), marker, name, dim(printable(displayPath(p))))
}
func list() error {
	c, err := loadConfig()
	if err != nil {
		return err
	}
	w := bufio.NewWriter(os.Stdout)
	discover(c, func(p string, kind folderKind) bool {
		_, err := w.WriteString(formatRow(p, kind) + "\x00")
		if err == nil {
			err = w.Flush()
		}
		return err == nil
	})
	return nil
}
