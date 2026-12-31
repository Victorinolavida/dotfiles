# Dotfiles

A terminal setup managed with [chezmoi](https://www.chezmoi.io/), including
zsh, tmux, Ghostty, Yazi, and command-line development tools.

## Requirements

- macOS, Debian/Ubuntu, Arch Linux, or Fedora, using the usual system package
  manager. Fedora Atomic desktops and other immutable systems are not supported
  by the bootstrap.
- [chezmoi](https://www.chezmoi.io/install/) and Git to initialize the dotfiles.
- Internet access to download packages, fonts, themes, and plugins.
- On Linux, `sudo` access. On macOS, the installer sets up Homebrew if needed;
  its installation may also require administrator access.

The bootstrap installs packages and Oh My Zsh, downloads external repositories,
installs tmux plugins, and may ask to change the login shell to zsh. Review the
scripts in `.chezmoiscripts/` and back up any existing configuration you want
to keep before applying.

## Getting started

On a new machine, install chezmoi and Git, then initialize this repository:

```sh
chezmoi init https://github.com/Victorinolavida/dotfiles.git
chezmoi diff
chezmoi apply
```

`chezmoi diff` previews changes to managed files; `chezmoi apply` runs the
bootstrap and writes those files. Check the installer output for warnings, then
start a new zsh session. Select **JetBrainsMono Nerd Font** in your terminal to
see the configured icons. On macOS or Debian/Ubuntu, install Ghostty separately
if you want to use its included configuration.

Try the tools by running `tmux`, `yazi`, `lazygit`, `lazydocker`, `btop`, or
`gdu`. Lazydocker needs a working Docker installation and daemon; Docker is not
installed by this bootstrap. Atuin initializes in zsh when available and provides
history search with `Ctrl+R`.

For the GitHub dashboard, authenticate once with `gh auth login`. The bootstrap
installs gh-dash as a GitHub CLI extension when already authenticated. Otherwise,
install it with `gh extension install dlvhdr/gh-dash`, then run `gh dash` to
browse pull requests and issues.

Run `focusd` for the Pomodoro timer. Press `Space` to start or pause and `q` to
close the interface; its daemon keeps the timer running. Reopen `focusd` to
check it, or run `focusd --stop-daemon` to stop the daemon.

## Shortcuts

The tmux prefix is `Ctrl+X`: press and release it before the next key.

| Shortcut | Action |
| --- | --- |
| `Ctrl+O` in zsh | Open the project sessionizer |
| `Ctrl+X`, then `f` in tmux | Open the project sessionizer, including from Neovim |
| `Ctrl+X`, then `o` in tmux | Open the SessionX session picker |
| `Ctrl+X`, then `p` in tmux | Go to the previous window in the current session |
| `Ctrl+X`, then `\|` or `-` | Split a pane |
| `Ctrl+X`, then `h`, `j`, `k`, or `l` | Move between panes |
| `Alt+T` in tmux | Open a terminal popup |
| `Ctrl+G` in zsh | Search file contents |

The sessionizer opens a shell in the selected project directory in a separate
tmux session; selecting it again returns to the existing session. Inside tmux,
the picker opens in a popup. Type to filter folders, then press `Enter` to open
the selected folder's shell session. `Ctrl+E` opens Neovim and `Ctrl+Y` opens
Yazi in a new window in that session. You can also run
`tmux-sessionizer /path/to/project` directly.

The picker searches `~/Development` and `~/Documents` up to three levels deep.
Edit `~/.config/tmux-sessionizer/config.json` with `chezmoi edit` to choose
search roots, set `max_depth` (the root is level 0; `0` means unlimited), add
directory names to `exclude`, or include hidden folders.
Built-in exclusions such as `.git`, `node_modules`, and `__pycache__` always
apply in addition to your exclusions. Recent selections are stored under
`${XDG_STATE_HOME:-~/.local/state}/tmux-sessionizer`.
Go, tmux, and fzf are required; chezmoi builds the sessionizer on apply.
See [the sessionizer project README](project/tmux-sessionizer/README.md) for
implementation notes.

## Dependencies installed by the bootstrap

| Category | Tools |
| --- | --- |
| Shell and terminal | zsh, Oh My Zsh, Powerlevel10k, tmux, JetBrainsMono Nerd Font |
| Navigation and search | Yazi, fzf, fd, ripgrep, zoxide, eza |
| Development | Git, GitHub CLI, gh-dash, Neovim, lazygit, lazydocker, direnv, Go, fnm, Python and libtmux |
| Utilities | bat, btop, Atuin, gdu, focusd, curl |

Homebrew installs the command-line packages on macOS; gh-dash is installed as a
GitHub CLI extension. On Linux, package
names and availability vary by distribution: the installer treats some tools,
including Yazi, lazydocker, Atuin, gdu, and GitHub CLI, as optional and warns if they are
unavailable. Install missing optional tools manually for your distribution.
Focusd is attempted from its Homebrew tap on macOS, or through Cargo on Linux
when Cargo is installed. If it is unavailable, see the [focusd installation
instructions](https://github.com/BibekBhusal0/focusd#installation); tap trust may
need to be granted interactively. On Linux, install Rust/Cargo first if needed,
then run `cargo install focusd --locked`.
Neovim and lazygit have Linux release-download fallbacks on supported
architectures; fnm has an installer fallback. Debian/Ubuntu also has an eza
repository fallback. The scripts install additional build, clipboard, and font
utilities as needed.

Chezmoi downloads Powerlevel10k, zsh plugins, and the tmux plugin manager as
externals; the post-install script installs the configured tmux plugins. On
Arch, the bootstrap attempts to install Ghostty from the system repositories. On
Fedora, it tries the repositories and then the community `scottames/ghostty`
COPR if needed. Ghostty is optional; see its [installation instructions](https://ghostty.org/docs/install/binary)
for other platforms.

### Window managers

[AeroSpace](https://github.com/nikitabobko/AeroSpace) on macOS and
[Sway](https://swaywm.org) on Linux share their shortcuts, gaps, and app rules.
Edit `.chezmoidata/wm.toml` in the source directory (`chezmoi cd`), then run
`chezmoi apply`; it generates `~/.aerospace.toml` on macOS and
`~/.config/sway/config` on Linux. Press `Alt+Shift+,` and then `Esc` to reload.

Shortcuts follow physical key positions on both systems, so they do not move
when the keyboard layout changes. On Linux, `Alt+Space` opens the app launcher
and `Alt+Shift+E` logs out. The `[wm.sway]` section sets the modifier key,
launcher, and keyboard layouts.

The bootstrap does not install either one. Install them separately:

```sh
brew install --cask nikitabobko/tap/aerospace   # macOS
sudo dnf install sway wmenu wireplumber         # Fedora
sudo pacman -S sway swaybg wmenu wireplumber    # Arch
```

On Linux, choose Sway at the login screen.

## Updating and troubleshooting

On an initialized machine, fetch and apply the latest dotfiles with:

```sh
chezmoi update
```

To edit a managed file, use `chezmoi edit ~/.zshrc` (or the path to another
managed file), then run `chezmoi diff` and `chezmoi apply`. If you edit a
managed destination directly, `chezmoi re-add ~/.zshrc` copies it back into the
source directory. Commit and push source changes when you want to share them
across machines.

Install scripts run once per script version; changing a script makes chezmoi run
it again on the next apply. Required package failures stop the bootstrap;
optional tools may need manual installation. To retry completed run-once
scripts, run the commands below. This resets the state of **all** run-once
scripts, so they will run again on the next apply.

```sh
chezmoi state delete-bucket --bucket=scriptState
chezmoi apply
```

If tmux plugins fail to install, start tmux and press `Ctrl+X`, then `I`.

On Linux, fallback downloads of Neovim v0.11.5 and lazygit v0.55.0 are pinned
and checked against SHA-256 digests. The Nerd Font fallback is pinned to v3.4.0
and checked as a ZIP archive. Distribution packages, Homebrew, Oh My Zsh, fnm,
chezmoi externals, and tmux plugins can still change upstream; this is not a
fully locked installation. Update pinned versions and digests together.
