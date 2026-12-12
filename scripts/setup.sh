#!/bin/sh
set -eu
umask 077
mkdir -p .cache/gotools .cache/nodetools
if [ ! -e .env ]; then
  tmp=$(mktemp .env.XXXXXX)
  trap 'rm -f "$tmp"' EXIT
  while IFS= read -r line; do
    case "$line" in
      *_PASSWORD=) line="$line$(od -An -N24 -tx1 /dev/urandom | tr -d ' \n')" ;;
    esac
    printf '%s\n' "$line"
  done < .env.example > "$tmp"
  ln "$tmp" .env
fi
