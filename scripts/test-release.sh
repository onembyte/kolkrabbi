#!/usr/bin/env bash
# Static release contract. Snapshot artifacts get a separate executable test.
set -uo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
CONFIG="$ROOT/.goreleaser.yaml"
MAKEFILE="$ROOT/Makefile"
CI="$ROOT/.github/workflows/ci.yml"
failures=0
checks=0

pass() { checks=$((checks + 1)); }
fail() { checks=$((checks + 1)); failures=$((failures + 1)); printf 'release: %s\n' "$1" >&2; }

contains() {
  local text="$1" label="$2"
  if [ -f "$CONFIG" ] && grep -Fq -- "$text" "$CONFIG"; then pass; else fail "$label"; fi
}

excludes() {
  local pattern="$1" label="$2"
  if [ -f "$CONFIG" ] && ! grep -Eq -- "$pattern" "$CONFIG"; then pass; else fail "$label"; fi
}

contains_file() {
  local file="$1" text="$2" label="$3"
  if [ -f "$file" ] && grep -Fq -- "$text" "$file"; then pass; else fail "$label"; fi
}

contains 'version: 2' "GoReleaser v2 schema is not pinned"
contains 'project_name: kolk' "release project name is not kolk"
contains 'main: ./cmd/kolk' "release does not build cmd/kolk"
contains 'binary: kolk' "archive binary is not named kolk"
contains 'CGO_ENABLED=0' "release build does not disable cgo"
contains '- -trimpath' "release build does not remove host paths"
# Functions are not copied into their callers, except in the packages whose loops need
# it: that is 340 KB of the README's 11 MiB. The last line that fits a package counts, so
# the general one comes first. A package that is renamed would lose its line unseen.
compiled="$(awk '/^ *gcflags:/{on=1; next} on && /^ *#/{next} on && /^ *- /{print $2; next} on{exit}' "$CONFIG")"
all='github.com/onembyte/kolkrabbi/...=-l'
if [ "$(printf '%s\n' "$compiled" | head -1)" = "$all" ]; then pass; else fail "release build copies functions into their callers everywhere"; fi
for package in diff redact tui zstd; do
  if printf '%s\n' "$compiled" | grep -Fxq "github.com/onembyte/kolkrabbi/internal/$package="; then pass; else fail "internal/$package is compiled without copying functions, and is slower for it"; fi
done
# Two packages of Go itself are 200 KB smaller like that.
for package in net/http crypto/tls; do
  if printf '%s\n' "$compiled" | grep -Fxq "$package=-l"; then pass; else fail "$package is compiled with functions copied into their callers, and is larger for it"; fi
done
for line in $(printf '%s\n' "$compiled" | tail -n +2); do
  package="${line%%=*}"
  folder="${package#github.com/onembyte/kolkrabbi/}"
  if [ "$folder" = "$package" ]; then folder="$(go env GOROOT)/src/$package"; else folder="$ROOT/$folder"; fi
  if [ -d "$folder" ]; then pass; else fail "release build has a line for $line, which is no package"; fi
done
# A release is built with the Go that go.mod names as its toolchain, because every workflow takes
# its Go from there. Without that line it is the oldest one that can build kolk, which has none
# of the security fixes since: 1.4.0 and all before it were built like that.
oldest="$(awk '$1 == "go" {print $2}' "$ROOT/go.mod")"
named="$(awk '$1 == "toolchain" {print $2}' "$ROOT/go.mod")"
if [[ "$named" =~ ^go1\.[0-9]+\.[0-9]+$ ]]; then pass; else fail "go.mod does not name the Go that a release is built with"; fi
if [ -n "$named" ] && [ "$named" != "go$oldest" ] && [ "$(printf '%s\n' "$oldest" "${named#go}" | sort -V | tail -1)" = "${named#go}" ]; then pass; else fail "a release is built with the oldest Go that can build it"; fi
for workflow in "$ROOT"/.github/workflows/*.yml; do
  # The weekly question is about the published release, which has a go.mod of its own.
  from=go.mod; if [ "${workflow##*/}" = vulnerabilities.yml ]; then from=released/go.mod; fi
  if [ "$(grep -c 'uses: actions/setup-go@' "$workflow")" -eq "$(grep -c "go-version-file: $from\$" "$workflow")" ] && ! grep -q 'go-version:' "$workflow"; then pass; else fail "${workflow##*/} does not take its Go from $from"; fi
done
contains_file "$ROOT/scripts/test-release-snapshot.sh" 'is not built with $named' "the rehearsal does not look at which Go the archives are built with"
# Who installs kolk from its source may have an older Go, and the README says which.
contains_file "$ROOT/README.md" "# Go ${oldest%.*}+" "the README does not say which Go can build kolk"
contains_file "$CI" 'run: make oldest-go' "CI does not build kolk with the oldest Go that go.mod allows"
contains 'internal/buildinfo.version={{.Version}}' "release version is not stamped"
contains 'internal/buildinfo.commit={{.FullCommit}}' "release commit is not stamped"
contains 'internal/buildinfo.date={{.Date}}' "release date is not stamped"
contains 'goos: [darwin, linux]' "release OS set must be exactly Darwin and Linux"
contains 'goarch: [amd64, arm64]' "release architecture set must be amd64 and arm64"
excludes 'windows|formats: \[zip\]' "Windows must not ship before its runtime checkpoint"
contains 'name_template: "kolk_{{ .Version }}_{{ .Os }}_{{ .Arch }}"' "archive names are not deterministic and versioned"
contains 'formats: [tar.gz]' "release archives are not tar.gz"
contains 'name_template: checksums.txt' "checksum manifest name drifted"
contains 'algorithm: sha256' "checksum algorithm is not explicit SHA-256"
contains 'cmd: cosign' "checksum manifest is not signed with Cosign"
contains 'signature: "${artifact}.sigstore.json"' "Cosign v3 bundle name is missing"
contains '"--bundle=${signature}"' "Cosign does not emit a verification bundle"
contains 'artifacts: checksum' "signature is not bound to the checksum manifest"
contains 'version_template: "1.4.0-dev.{{ .ShortCommit }}"' "snapshot version does not match the current release line"
contains '/blob/{{ .Tag }}/CHANGELOG.md)' "the release page does not lead to the changelog"
contains 'draft: false' "release would be left as a draft"
contains_file "$MAKEFILE" 'release-check:' "Makefile has no release-check target"
contains_file "$ROOT/scripts/check-budgets.sh" 'compile "$out/shipped"' "the size check does not compile kolk as a release does"
contains_file "$CI" 'run: make release-check' "CI does not enforce the release contract"

if [ "$failures" -ne 0 ]; then
  printf 'release: %d/%d checks failed\n' "$failures" "$checks" >&2
  exit 1
fi
printf 'release: %d checks passed\n' "$checks"
