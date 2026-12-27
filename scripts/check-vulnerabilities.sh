#!/usr/bin/env bash
# Whether kolk calls code with a known vulnerability, in Go itself or in a module it uses, when it
# is built with the Go that a release is built with. It asks vuln.go.dev, so it is online and not a
# part of `make check`: a new entry there would turn a tree red that nobody has touched.
#
# usage: check-vulnerabilities.sh [folder]   another kolk than this one, as the published release
set -euo pipefail
cd "${1:-$(dirname "$0")/..}"

readonly CHECKER=golang.org/x/vuln/cmd/govulncheck@v1.11.0

die() { printf 'vulnerabilities: %s\n' "$1" >&2; exit 1; }

named="$(awk '$1 == "toolchain" {print $2}' go.mod)"
[ -n "$named" ] || die "go.mod does not name the Go that a release is built with (its toolchain line)"
have="$(go env GOVERSION)"
[ "$have" = "$named" ] || die "this is $have, and a release is built with $named: the answer would be for another program"

# kolk has files that only one of the systems compiles. The checker itself runs on this one, so
# only what it looks at is for the other.
failed=""
for system in darwin linux; do
  printf 'vulnerabilities: kolk for %s, built with %s\n' "$system" "$named"
  go run -exec "env GOOS=$system" "$CHECKER" ./cmd/kolk || failed="$failed $system"
done
[ -z "$failed" ] || die "on$failed kolk calls code with a known vulnerability, or could not be looked at; if a newer Go has the fix, name it in the toolchain line of go.mod"
