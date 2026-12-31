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

To create a folder without leaving the picker, highlight its parent and press
`Ctrl+N`. The prompt holds the full path: type a name after it (`client/api`
creates both levels), or edit it with `Backspace` for a character and `Ctrl+D`
for the last folder. If nothing matches your search, `Ctrl+N` offers the typed
text as a new folder in the first configured root. `Enter`, `Ctrl+E`, and `Ctrl+Y` create and open it; `Esc` returns to the picker.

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

## Additional tools (not installed by the bootstrap)

These are the other tools on my Mac, as of 2026-12-30. The dotfiles work without
them, and `chezmoi apply` does not install them. Together with the bootstrap
table above, this is the full list of command-line tools I install myself.

| Category | Tools |
| --- | --- |
| Containers and Kubernetes | colima, k9s, helm, kind, minikube, Docker Desktop (docker, docker-compose, kubectl) |
| Databases and APIs | dbmate, pgcli, sqlc, supabase, buf, k6 |
| Cloud and deployment | AWS CLI, aws-cdk, vercel |
| AI | Claude Code, codex, ollama |
| Go | air, dlv, gopls, gofumpt, goimports, godef, godoc, gomodifytags, gore, gotests, impl, wails, golangci-lint |
| JavaScript and TypeScript | Bun, pnpm, corepack, typescript, typescript-language-server, prettier |
| Python | uv, ruff, basedpyright |
| Rust | rustup, rust (Homebrew), cargo-sweep |
| .NET | .NET SDK 10, csharp-ls, dotnet-ef |
| Shell, Lua, and web editor tooling | shellcheck, shfmt, stylua, bash-language-server, yaml-language-server, vscode-langservers-extracted, tree-sitter-cli |
| Editors and window management | emacs-mac 29, emacs-lsp-booster, VS Code (`code`), Zed, Ghostty, AeroSpace |
| Build tools and libraries | cmake, meson, gcc, libgccjit, libtool, mingw-w64, just, portaudio |
| Terminal and system utilities | zellij, coreutils, tree, wget, mtr, ispell |
| Media and documents | ffmpeg, poppler, BasicTeX |
| Fonts | Fira Code, IntoneMono Nerd Font |
| Learning | bootdev |
| Package managers | Nix |

To reinstall them, run only the groups you need.

Homebrew:

```sh
brew install basedpyright buf cmake colima coreutils dbmate ffmpeg gcc \
  golangci-lint helm ispell k6 kind libgccjit libtool meson mingw-w64 minikube \
  mtr ollama pgcli poppler portaudio prettier ruff rust shellcheck shfmt sqlc \
  stylua tree typescript-language-server wget
brew install derailed/k9s/k9s supabase/tap/supabase \
  railwaycat/emacsmacport/emacs-mac@29
brew install --cask basictex codex ghostty nikitabobko/tap/aerospace \
  font-fira-code font-intone-mono-nerd-font
```

npm (global packages belong to the active fnm Node version, so repeat this after
switching versions):

```sh
npm install -g aws-cdk bash-language-server corepack pnpm tree-sitter-cli \
  typescript typescript-language-server vercel vscode-langservers-extracted \
  yaml-language-server
```

Go:

```sh
go install github.com/air-verse/air@latest
go install github.com/bootdotdev/bootdev@latest
go install github.com/go-delve/delve/cmd/dlv@latest
go install github.com/rogpeppe/godef@latest
go install golang.org/x/tools/cmd/godoc@latest
go install golang.org/x/tools/cmd/goimports@latest
go install golang.org/x/tools/gopls@latest
go install mvdan.cc/gofumpt@latest
go install github.com/fatih/gomodifytags@latest
go install github.com/x-motemen/gore/cmd/gore@latest
go install github.com/cweill/gotests/gotests@latest
go install github.com/josharian/impl@latest
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

Cargo and .NET:

```sh
cargo install --locked cargo-sweep emacs-lsp-booster just zellij
dotnet tool install -g csharp-ls
dotnet tool install -g dotnet-ef
```

Install the rest from their official sites:
[AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html),
[Bun](https://bun.sh/docs/installation),
[Claude Code](https://code.claude.com/docs/en/setup),
[Docker Desktop](https://docs.docker.com/desktop/setup/install/mac-install/),
[.NET SDK](https://dotnet.microsoft.com/download),
[Nix](https://nixos.org/download/),
[rustup](https://rustup.rs/),
[uv](https://docs.astral.sh/uv/getting-started/installation/),
[VS Code](https://code.visualstudio.com/docs/setup/mac), and
[Zed](https://zed.dev/download).

This list is maintained by hand. To see what is currently installed, run
`brew leaves`, `brew list --cask`, `npm ls -g --depth=0`, `ls ~/go/bin`,
`cargo install --list`, and `dotnet tool list -g`.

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
