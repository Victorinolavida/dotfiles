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

The tmux prefix is `Ctrl+X`: press it, release it, then press `|` or `-` to split
a pane, `h`, `j`, `k`, or `l` to move between panes, or `f` for the project
session picker. `Alt+T` opens a terminal popup. In zsh, `Ctrl+O` opens the tmux
sessionizer and `Ctrl+G` searches file contents.

## Dependencies installed by the bootstrap

| Category | Tools |
| --- | --- |
| Shell and terminal | zsh, Oh My Zsh, Powerlevel10k, tmux, JetBrainsMono Nerd Font |
| Navigation and search | Yazi, fzf, fd, ripgrep, zoxide, eza |
| Development | Git, Neovim, lazygit, lazydocker, direnv, Go, fnm, Python and libtmux |
| Utilities | bat, btop, Atuin, gdu, curl |

Homebrew installs the listed command-line packages on macOS. On Linux, package
names and availability vary by distribution: the installer treats some tools,
including Yazi, lazydocker, Atuin, and gdu, as optional and warns if they are
unavailable. Install missing optional tools manually for your distribution.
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
