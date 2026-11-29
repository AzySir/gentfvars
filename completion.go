package main

import (
	"fmt"
	"io"
	"strings"
)

func runCompletion(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "Usage: gentfvars completion bash|zsh")
		return 2
	}
	switch args[0] {
	case "bash":
		fmt.Fprint(stdout, bashCompletion)
		return 0
	case "zsh":
		fmt.Fprint(stdout, zshCompletion)
		return 0
	default:
		fmt.Fprintf(stderr, "unsupported shell %q\nUsage: gentfvars completion bash|zsh\n", args[0])
		return 2
	}
}

// bashCompletion completes file names after --json= and -json=. The shell
// otherwise treats "--json=partial" as one flag token and offers no files.
const bashCompletion = `_gentfvars_complete() {
  local cur="${COMP_WORDS[COMP_CWORD]}"
  local prefix partial searchdir base name entry
  COMPREPLY=()

  if [[ "$cur" == --json=* || "$cur" == -json=* ]]; then
    prefix="${cur%%=*}="
    partial="${cur#*=}"
    if [[ "$partial" == */* ]]; then
      searchdir="${partial%/*}"
      base="${partial##*/}"
      [[ -z "$searchdir" ]] && searchdir="/"
    else
      searchdir="."
      base="$partial"
    fi

    local IFS=$'\n'
    for entry in "$searchdir"/* "$searchdir"/.[!.]*; do
      [[ -e "$entry" ]] || continue
      name="${entry##*/}"
      [[ "$name" == "$base"* ]] || continue
      if [[ "$partial" == */* ]]; then
        if [[ "$searchdir" == "/" ]]; then
          entry="/$name"
        else
          entry="$searchdir/$name"
        fi
      else
        entry="$name"
      fi
      if [[ -d "$searchdir/$name" || ( "$searchdir" == "/" && -d "/$name" ) ]]; then
        COMPREPLY+=("${prefix}${entry}/")
      elif [[ "$name" == *.json ]]; then
        COMPREPLY+=("${prefix}${entry}")
      fi
    done
    return
  fi

  COMPREPLY=( $(compgen -W "completion --json= -json= --help -h" -- "$cur") )
}

complete -o nospace -F _gentfvars_complete gentfvars
complete -o nospace -F _gentfvars_complete ./gentfvars
`

// zshCompletion completes JSON paths in the same word as --json=.
// Source it, or let compinit load it from a file named _gentfvars.
const zshCompletion = `#compdef gentfvars ./gentfvars

_gentfvars() {
  _arguments -S \
    '(--json -json)'{--json=,-json=}'[JSON file to convert]:filename:_files -g "*.json"' \
    '(-)1: :_gentfvars_commands' \
    '(--help -h)'{--help,-h}'[show help]'
}

_gentfvars_commands() {
  local -a commands
  commands=(
    'completion:print a shell completion script'
  )
  _describe 'command' commands
}

if whence compdef >/dev/null 2>&1; then
  compdef _gentfvars gentfvars
  compdef _gentfvars ./gentfvars
fi
`

func completionHelp() string {
	return strings.TrimSpace(`
Load completions in this shell:

  source <(gentfvars completion zsh)    # zsh
  source <(gentfvars completion bash)   # bash

After that, tab completes JSON paths in --json=filename.json.
`)
}
