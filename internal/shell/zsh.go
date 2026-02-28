package shell

func renderZshInitScript() string {
	return `__wt_is_passthrough_subcommand() {
  case "${1-}" in
    init|version|help)
      return 0
      ;;
    *)
      return 1
      ;;
  esac
}

wt() {
  emulate -L zsh

  if __wt_is_passthrough_subcommand "${1-}"; then
    command wt "$@"
    return $?
  fi

  if [[ ! -t 1 ]]; then
    command wt "$@"
    return $?
  fi

  local output exit_code
  output="$(command wt "$@")"
  exit_code=$?

  if (( exit_code != 0 )); then
    if [[ -n "$output" ]]; then
      printf '%s\n' "$output"
    fi
    return $exit_code
  fi

  if [[ -n "$output" ]] && [[ "$output" != *$'\n'* ]] && [[ "$output" = /* ]] && [[ -d "$output" ]]; then
    builtin cd -- "$output" || return $?
    return 0
  fi

  if [[ -n "$output" ]]; then
    printf '%s\n' "$output"
  fi
}
`
}
