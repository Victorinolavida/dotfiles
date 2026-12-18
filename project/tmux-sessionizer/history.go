package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func historyPath() string { return filepath.Join(stateDir(), "tmux-sessionizer", "recent.json") }
func history() []string {
	b, e := os.ReadFile(historyPath())
	if e != nil {
		return nil
	}
	var p []string
	_ = json.Unmarshal(b, &p)
	return p
}
func saveHistory(path string) error {
	list := []string{path}
	for _, p := range history() {
		if p != path && len(list) < 200 {
			list = append(list, p)
		}
	}
	if e := os.MkdirAll(filepath.Dir(historyPath()), 0700); e != nil {
		return e
	}
	b, e := json.Marshal(list)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(historyPath()), "recent-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(f.Name(), historyPath())
}
