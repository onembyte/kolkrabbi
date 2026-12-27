#!/usr/bin/env bash
# What one part of the root module's tests is, for a machine that takes too long for all.
#
#   scripts/test-part.sh rest     the arguments of `go test` for all packages but the slow one
#   scripts/test-part.sh 2/3      those for the second of three parts of the slow one
#   scripts/test-part.sh          those for all of it
#   scripts/test-part.sh --list [part]
#                                 what is in it, a package or a test a line, to compare
#
# The tests of a saga start git some 200,000 times. GitHub's Mac takes more than half an
# hour for that, and what else runs there meanwhile misses its own limits.
set -euo pipefail
cd "$(dirname "$0")/.."

slow=github.com/onembyte/kolkrabbi/internal/engine/saga

list=""
if [ "${1:-}" = "--list" ]; then list=1; shift; fi
part="${1:-}"

others() { go list ./... | grep -Fxv "$slow"; }
# Every m-th test, beginning with the n-th: big ones stand together in a file.
tests() { go test -list . "$slow" | grep '^Test' | awk -v n="$1" -v m="$2" 'NR % m == n % m'; }

case "$part" in
  "") if [ -n "$list" ]; then others; tests 1 1; else echo ./...; fi ;;
  rest) others ;;
  [1-9]/[1-9])
    n="${part%/*}" m="${part#*/}"
    if [ "$n" -gt "$m" ]; then echo "test-part: there is no part $part" >&2; exit 2; fi
    names="$(tests "$n" "$m")"
    if [ -n "$list" ]; then printf '%s\n' "$names"; else
      printf '%s\n' -run "^($(printf '%s' "$names" | tr '\n' '|'))\$" "$slow"
    fi ;;
  *) echo "test-part: unknown part: $part" >&2; exit 2 ;;
esac
