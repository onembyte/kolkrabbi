#!/usr/bin/env bash
# Every action every workflow runs must be pinned by commit SHA.
#
# A tag is a moving pointer that the action's owner can repoint at any time, so
# `@v5` means "whatever that account publishes next" — which is a credential
# decision, not a version one. These jobs check out the repository, and one of
# them (smoke) holds a live API key.
#
# The rule is mechanical: a 40-character hex SHA, followed by a comment naming
# the human-readable version, so a reader can see what the digest is supposed to
# be and `gh api repos/<action>/git/ref/tags/<tag>` can confirm it.
set -uo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
failures=0
checks=0

pass() { checks=$((checks + 1)); }
fail() { checks=$((checks + 1)); failures=$((failures + 1)); printf 'workflow pins: %s\n' "$1" >&2; }

shopt -s nullglob
workflows=("$ROOT"/.github/workflows/*.yml)
if [ "${#workflows[@]}" -gt 0 ]; then pass; else fail "no workflows found — the extraction broke, not the pins"; fi

for workflow in "${workflows[@]}"; do
  name="$(basename "$workflow")"
  while IFS= read -r line; do
    ref="${line#*uses: }"
    ref="${ref%% *}"
    case "$ref" in
      ./*|docker://*) pass; continue ;;  # a local action is this repository
    esac
    digest="${ref##*@}"
    if [ ${#digest} -eq 40 ] && [[ "$digest" =~ ^[0-9a-f]{40}$ ]]; then pass; else
      fail "$name uses $ref, which is a moving tag rather than a commit SHA"
      continue
    fi
    if printf '%s' "$line" | grep -q '# v'; then pass; else
      fail "$name pins $ref with no '# vN' comment saying which version it is"
    fi
  done < <(grep -E '^\s*(-\s*)?uses:' "$workflow")
done

# A tool a workflow downloads is the same decision as an action it runs. The
# golangci-lint action's `version:` input is not a `uses:` line, so the loop
# above never saw it, and `version: latest` meant a linter that could change
# under a tree nobody touched — a green main going red with no commit
# (OPTIMIZATION_PLAN.md O11). It must name an exact vN.N.N, and the Makefile's
# install hint must send a developer to that same one.
lint_versions="$(grep -A3 -E 'uses:\s*golangci/golangci-lint-action@' "$ROOT"/.github/workflows/*.yml |
  grep -E '^\S*[-:]?\s*version:' | sed -E 's/.*version:[[:space:]]*//' | tr -d '"'"'"'\r' | sort -u)"
if [ -z "$lint_versions" ]; then
  fail "no golangci-lint-action version input found — the pin check has nothing to check"
else
  pass
  while IFS= read -r v; do
    [ -n "$v" ] || continue
    if [[ "$v" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then pass; else
      fail "golangci-lint-action is set to '$v', which is a moving version rather than an exact vN.N.N"
      continue
    fi
    hint="$(sed -n 's/^GOLANGCI_LINT_VERSION[[:space:]]*:=[[:space:]]*//p' "$ROOT/Makefile" | tr -d ' \r')"
    if [ "$hint" = "$v" ]; then pass; else
      fail "the Makefile installs golangci-lint $hint while CI pins $v"
    fi
  done <<< "$lint_versions"
fi

# O10: ordinary pushes must run race instrumentation and preserve a coverage
# report, not only the normal pass/fail suite. Keep the tooling read-only.
ci="$ROOT/.github/workflows/ci.yml"
for required in 'race-and-coverage:' 'go test -race -timeout 30m -coverprofile=coverage.out -count=1 ./...' 'go tool cover -func=coverage.out' 'uses: actions/upload-artifact@' 'path: coverage.out'; do
  if grep -Fq "$required" "$ci"; then pass; else
    fail "CI lacks the race/coverage contract: $required"
  fi
done

# kolk behaves differently where there is no git repository, and a test that
# only passes inside one goes unseen in a checkout. One of the runs is
# therefore made without .git, and only one: the others are the checkout.
if sed -n '/^  race-and-coverage:/,/^  guardrails:/p' "$ci" |
  awk '/^ +mv \.git /{moved=1} /go test -race/{outside=moved} END{exit !outside}'; then pass; else
  fail "the race job no longer runs the tests outside a git checkout"
fi
if [ "$(grep -cE '^ +mv \.git ' "$ci")" -le 1 ]; then pass; else
  fail "more than one CI job runs without .git; one must stay a checkout"
fi

# After a commit a newer git tidies up behind the test that made it, and is
# still writing when the test deletes its folder. Every run has the settings
# that keep it from doing so, and not those of the machine.
tests_git="$ROOT/scripts/test.gitconfig"
for asked in user.useConfigOnly=true gc.auto=0 maintenance.auto=false; do
  if [ "$(git config --file "$tests_git" "${asked%%=*}" 2>/dev/null)" = "${asked#*=}" ]; then pass; else
    fail "the tests' git settings lack $asked"
  fi
done
if grep -Fq 'export GIT_CONFIG_GLOBAL="$PWD/scripts/test.gitconfig" GIT_CONFIG_SYSTEM=/dev/null' "$ROOT/scripts/test.sh"; then pass; else
  fail "scripts/test.sh does not give the tests their git settings"
fi
# On GitHub's Mac the tests are run in parts, one job each. What is in none of
# them is not tested there, and nobody would see it.
parts="$(sed -n '/^  test:/,/^  [a-z-]*:$/p' "$ci" | sed -n 's/.*os: macos-latest, part: "\([^"]*\)".*/\1/p')"
in_parts="$(for part in $parts; do "$ROOT/scripts/test-part.sh" --list "$part" || echo "no such part: $part"; done | sort)"
in_all="$("$ROOT/scripts/test-part.sh" --list | sort)"
if [ -n "$in_all" ] && [ "$in_parts" = "$in_all" ]; then pass; else
  fail "the parts of the Mac's test job are not all the tests, each once"
  diff <(printf '%s\n' "$in_all") <(printf '%s\n' "$in_parts") | head -5 >&2
fi
if grep -Fq 'KOLK_TEST_PART: ${{ matrix.part }}' "$ci" && grep -Fq 'test-part.sh' "$ROOT/scripts/test.sh"; then pass; else
  fail "the parts of the Mac's test job do not reach scripts/test.sh"
fi
if sed -n '/^  race-and-coverage:/,/^  guardrails:/p' "$ci" | grep -Fq 'GIT_CONFIG_GLOBAL: ${{ github.workspace }}/scripts/test.gitconfig'; then pass; else
  fail "the race job does not give the tests their git settings"
fi

if [ "$failures" -eq 0 ]; then
  printf 'workflow pins: %d checks passed\n' "$checks"
else
  printf 'workflow pins: %d of %d checks failed\n' "$failures" "$checks" >&2
  exit 1
fi
