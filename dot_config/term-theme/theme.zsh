# Adapts the shell to the mode saved by `term-theme`. Sourced by ~/.zshrc after
# ~/.p10k.zsh. Dark is the default.
if [[ "$(cat ~/.local/state/term-theme/mode 2>/dev/null)" == light ]]; then
  export FZF_DEFAULT_OPTS_FILE=~/.config/term-theme/fzf-light.opts

  # The prompt uses fixed 256-color numbers made for dark backgrounds. Replace
  # each one with a similar color that is readable on the light background.
  typeset -gA _term_theme_p10k=(
    31 24  38 24  74 24  81 24  117 24  39 25  32 25  33 25  110 25  67 25
    68 26  103 60  76 22  70 22  34 22  35 22  72 22  196 124  160 124  166 124
    178 94  180 94  208 94  130 94  172 94  215 94  220 94  244 241  242 241
    101 58  66 23  37 23  134 91  168 125  161 125  129 92  135 92  99 56  96 127
  )
else
  unset FZF_DEFAULT_OPTS_FILE
  # Prompt colors that are too dim on the dark background
  typeset -gA _term_theme_p10k=(
    31 74  160 203  196 203  244 102  242 102  66 109  32 67  134 177
    94 179  96 139  99 103  125 198  129 140  130 208  161 204  166 173
  )
fi

if (( $#_term_theme_p10k )); then
  () {
    emulate -L zsh -o extended_glob
    local MATCH name value; local -a match mbegin mend
    for name in ${(k)parameters[(I)POWERLEVEL9K_*_(FOREGROUND|EXPANSION)]}; do
      [[ ${(Pt)name} == scalar* ]] || continue
      value=${(P)name}
      if [[ $value == <-> ]]; then
        value=${_term_theme_p10k[$value]:-$value}
      else
        value=${value//(#b)\%(<->)F/%${_term_theme_p10k[$match[1]]:-$match[1]}F}
      fi
      typeset -g -- "$name=$value"
    done
    (( $+functions[my_git_formatter] )) &&
      functions[my_git_formatter]=${functions[my_git_formatter]//(#b)\%(<->)F/%${_term_theme_p10k[$match[1]]:-$match[1]}F}
  }
fi
unset _term_theme_p10k

export BAT_THEME=ansi                    # follows the terminal palette
typeset -gA ZSH_HIGHLIGHT_STYLES
ZSH_HIGHLIGHT_STYLES[comment]='fg=8'     # the default is black, unreadable on dark
