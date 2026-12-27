#!/usr/bin/env bash
# Run the tests for EVERY module in the repo.
#
# Use this, never a bare `go test ./...`. A nested module's tests are invisible
# to it: `go test ./...` in the root prints ok and exits 0 while a nested module
# containing an unconditional t.Fatal is simply never run. From the day
# tools/go.mod exists, bare ./... is a lie, and this script is the truth.
#
# One run per module, not two (OPTIMIZATION_PLAN.md O9). The run is verbose and
# tee'd to a log; the test count is grepped out of that log instead of paid for
# with a second run, and the module's real exit status is recovered through
# ${PIPESTATUS[0]} rather than tee's.
#
# The root module's log lands at ${KOLK_TEST_LOG:-<temp>} so that
# scripts/check-budgets.sh can read the test-count floor and the sandbox
# overhead line out of this run instead of taking a third one. `make check`
# and CI set the variable; `make test` on its own still works without it.
set -euo pipefail
cd "$(dirname "$0")/.."

logdir="$(mktemp -d)"
trap 'rm -rf "$logdir"' EXIT

# The tests do not see the git settings of whoever runs them. The file says why
# it has the ones it has.
export GIT_CONFIG_GLOBAL="$PWD/scripts/test.gitconfig" GIT_CONFIG_SYSTEM=/dev/null

root_log="${KOLK_TEST_LOG:-$logdir/root.log}"
mkdir -p "$(dirname "$root_log")"

# KOLK_TEST_PART has only a part of the root module run: scripts/test-part.sh.
root_tests=()
while IFS= read -r argument; do root_tests+=("$argument"); done < <(./scripts/test-part.sh ${KOLK_TEST_PART:+"$KOLK_TEST_PART"})
if [ "${#root_tests[@]}" -eq 0 ]; then echo "no tests to run: ${KOLK_TEST_PART:-all}" >&2; exit 2; fi

fail=0
total=0
n=0

while IFS= read -r gomod; do
  dir="$(dirname "$gomod")"
  echo "── ${dir#./} ──"
  if [ "$dir" = "." ]; then
    log="$root_log"
    what=("${root_tests[@]}")
  else
    what=(./...)
    n=$(( n + 1 ))
    log="$logdir/module-$n.log"
  fi

  set +e
  # The limit is there for a test that hangs. Go's own is ten minutes for a package, and
  # those that work with git take longer than that on a small Mac.
  (cd "$dir" && go test -count=1 -timeout 30m -v "$@" "${what[@]}") 2>&1 | tee "$log" >/dev/null
  rc=${PIPESTATUS[0]}
  set -e

  count="$(grep -c '^=== RUN' "$log" || true)"
  echo "   tests: $count"
  total=$(( total + count ))

  if [ "$rc" -ne 0 ]; then
    fail=1
    # -v output for a whole module is megabytes, so only the failures are
    # lifted out of the log; the log itself is the temp file above. On a CI
    # machine that file is gone afterwards, so what each failed test said comes
    # along: without it a failure that happens once cannot be explained.
    echo "   FAILED (exit $rc) — failures from $log:"
    awk '
      /^=== (RUN|NAME|CONT|PAUSE) / { test = $3; next }
      /^ *--- (PASS|SKIP): / { delete said[$3]; delete lines[$3]; test = ""; next }
      /^ *--- FAIL: / { print; printf "%s", said[$3]; delete said[$3]; test = $3; next }
      /^(FAIL|panic:|fatal error:)/ { print; test = ""; next }
      /^(ok|PASS|\?) *\t?/ { test = ""; next }
      test != "" && ++lines[test] <= 30 { said[test] = said[test] "    " $0 "\n" }
    ' "$log" | head -120 | sed 's/^/   /'
  fi
# bench/tasks/*/repo are benchmark fixtures. Most of them fail on purpose --
# that is the whole point of a task -- so they are not this repository's tests.
# bench/validate-tasks.sh is what checks them.
done < <(find . -name go.mod -not -path './.git/*' -not -path '*/node_modules/*' -not -path './bench/*' | sort)

echo "── total: $total tests across all modules ──"
exit $fail
