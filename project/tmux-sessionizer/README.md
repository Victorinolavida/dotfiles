# tmux-sessionizer

A standalone Go program used by the dotfiles. It searches configured folder
trees with fzf and creates or switches to a tmux session per folder.
`chezmoi apply` builds it from this directory into `~/.local/bin/tmux-sessionizer`.
This directory is ignored as a chezmoi destination; it is still tracked in Git.
Go, tmux, and fzf are required. Neovim, Yazi, and Git are optional features.

Configuration lives in `~/.config/tmux-sessionizer/config.json`. Roots accept
`~`; every entry in `roots` is searched recursively. `max_depth` limits levels
below each root (the root is level 0); `0` or an omitted field means unlimited.
The managed config sets it to 3. `exclude` adds directory
names to the built-in ignore list in `config.go`, and `include_hidden` controls
whether other hidden folders are searched. Built-in exclusions apply even when
hidden folders are enabled. An explicit root can itself be hidden. History and
active sessions are only shown if they satisfy the same roots, depth, and ignore rules.
The picker does not require project markers.

Each row shows the folder name and its full path in aligned columns. A filled
dot marks an open session and a hollow dot a recent folder; both are listed first.
Names over 30 characters are shortened, but the search also covers the full path.
The preview lists folders before files, and moves below the list when
the picker is under about 100 columns wide. Recent projects
are stored in `$XDG_STATE_HOME/tmux-sessionizer/recent.json`, or
`~/.local/state/tmux-sessionizer/recent.json` by default.

Enter opens the selected folder's shell session. Ctrl+E and Ctrl+Y create a new
Neovim or Yazi window in that session.
Ctrl+N edits the full path of a new folder, starting from the highlighted one, or
from the first existing root plus the typed text when nothing matches. Ctrl+D
deletes the last folder of the path. The path must start with `~/` or `/`;
missing parents are created and an existing folder is simply opened. A folder
outside the roots, below `max_depth`, or with an excluded or hidden name opens
but is not listed later.
Ctrl+N therefore no longer moves down in the list; use the arrows or Ctrl+J.
A direct path argument opens a shell
session without the picker. Existing sessions use the previous shell script's
POSIX cksum-based names. A popup is used for a tmux client; the parent process
switches that client only after the popup exits, to avoid killing the picker.

Internal commands `--list`, `--preview`, and `--pick-to` support listing and
popup handling; they are not user-facing APIs. The picker sends base64-encoded
paths in NUL-delimited records so spaces and unusual characters remain safe.
Run `go test ./...` in this directory before changing discovery or naming.

The program is organized by responsibility: `main.go` handles command dispatch
and the popup lifecycle; `config.go` handles configuration and paths;
`discovery.go` finds folders; `history.go` stores recent selections;
`picker.go` runs fzf and renders previews; and `tmux.go` manages sessions,
windows, and legacy-compatible session names.
