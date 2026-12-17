# Dotfiles

These dotfiles are managed with [chezmoi](https://www.chezmoi.io/). On a new
machine, install chezmoi and run:

```sh
chezmoi init --apply <repository-url>
```

On a machine that is already initialized, update and apply with
`chezmoi update`. The install scripts run once per script version; changing an
install script makes chezmoi run it again on the next apply.

The bootstrap supports macOS, Debian/Ubuntu, Arch and Fedora with their usual
package managers. Fedora Atomic desktops and other immutable systems require a
different installation method and are not supported by the bootstrap. Linux
setup needs internet access and sudo. It installs packages, downloads some tools
and fonts, installs Oh My Zsh and tmux plugins, and may ask to change the login
shell to zsh. Review the scripts under `.chezmoiscripts` before applying.

On Arch, the bootstrap attempts to install Ghostty from the system repositories.
On Fedora, it tries the system repositories and then enables the community
`scottames/ghostty` COPR if needed. Ghostty installation is optional: a failure
is reported without stopping the rest of the setup. See the [Ghostty package
instructions](https://ghostty.org/docs/install/binary) for alternatives.
JetBrainsMono Nerd Font is installed through the package manager when available
or downloaded to the user's font directory.

On Linux, fallback downloads of Neovim v0.11.5 and lazygit v0.55.0 are pinned
and checked against SHA-256 digests. The Nerd Font fallback is pinned to v3.4.0
and checked as a ZIP archive. Distribution packages, Homebrew, Oh My Zsh, fnm,
chezmoi externals and tmux plugins can still change upstream; this is not a
fully locked installation. Update the pinned versions and digests together.

Check installer warnings after applying. Required packages stop the bootstrap
if installation fails; optional tools may need manual installation. To retry a
completed run-once script, use `chezmoi state delete-bucket --bucket=scriptState`
and then `chezmoi apply` (this resets the state of all run-once scripts).
