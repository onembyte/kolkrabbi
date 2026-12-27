#!/usr/bin/env bash
# Independent contract for the deploy-ready static landing page.
set -uo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SITE="$ROOT/site"
DEPLOY_DOC="$ROOT/docs/cloudflare-pages.md"
failures=0
checks=0

pass() { checks=$((checks + 1)); }
fail() { checks=$((checks + 1)); failures=$((failures + 1)); printf 'site: %s\n' "$1" >&2; }

require_file() {
  if [ -f "$SITE/$1" ]; then pass; else fail "missing $1"; fi
}

contains() {
  local file="$1" text="$2" label="$3"
  if [ -f "$SITE/$file" ] && grep -Fq -- "$text" "$SITE/$file"; then pass; else fail "$label"; fi
}

# The inverse pin: a sentence that used to be true and now would be a lie. A
# flipped claim needs both -- the new wording present, the old wording gone --
# or a stale copy survives in a page nobody re-read.
not_contains() {
  local file="$1" text="$2" label="$3"
  if [ -f "$SITE/$file" ] && ! grep -Fq -- "$text" "$SITE/$file"; then pass; else fail "$label"; fi
}

contains_deploy_doc() {
  local text="$1" label="$2"
  if [ -f "$DEPLOY_DOC" ] && grep -Fq -- "$text" "$DEPLOY_DOC"; then pass; else fail "$label"; fi
}

script_tags_are_safe() {
  local file="$1" bad
  bad=$(grep -o '<script[^>]*>' "$SITE/$file" 2>/dev/null \
    | grep -vx '<script src="app.js" defer>' \
    | grep -vx '<script type="application/ld+json">' || true)
  if [ -z "$bad" ]; then pass; else fail "$file runs a script that is neither app.js nor JSON-LD data: $bad"; fi
}

json_ld_parses() {
  local file="$1"
  command -v python3 >/dev/null 2>&1 || return 0
  if python3 - "$SITE/$file" <<'PYEOF'
import json, re, sys
html = open(sys.argv[1], encoding="utf-8").read()
blocks = re.findall(r'<script type="application/ld\+json">(.*?)</script>', html, re.S)
sys.exit(0 if blocks and all(json.loads(b) for b in blocks) else 1)
PYEOF
  then pass; else fail "$file has structured data that is not valid JSON"; fi
}

sitemap_covers_pages() {
  local page rel url
  while IFS= read -r page; do
    rel=${page#"$SITE"/}
    [ "$rel" = "404.html" ] && continue
    case "$rel" in
      index.html) url="https://kolkrabbi.francomichetti.com/" ;;
      */index.html) url="https://kolkrabbi.francomichetti.com/${rel%index.html}" ;;
      *) url="https://kolkrabbi.francomichetti.com/${rel%.html}" ;;
    esac
    if grep -Fq "<loc>$url</loc>" "$SITE/sitemap.xml" 2>/dev/null; then pass; else fail "sitemap.xml does not list $url"; fi
  done <<EOF
$(find "$SITE" -name '*.html' | sort)
EOF
}

# A comparison page that opens with its own strengths is an advertisement.
# Whatever else changes, "where Kolkrabbi is behind" must come first.
behind_comes_first() {
  local file="$1" behind ahead
  behind=$(grep -n 'id="behind"' "$SITE/$file" | head -1 | cut -d: -f1)
  ahead=$(grep -n 'id="ahead"' "$SITE/$file" | head -1 | cut -d: -f1)
  if [ -n "$behind" ] && [ -n "$ahead" ] && [ "$behind" -lt "$ahead" ]; then
    pass
  else
    fail "$file must put what the other tool does better before what Kolkrabbi does better"
  fi
}

background_is_fixed() {
  local body_rule
  body_rule=$(sed -n '/^body {$/,/^}$/p' "$SITE/styles.css")
  if printf '%s' "$body_rule" | grep -q 'linear-gradient'; then
    fail "the grid is painted on body, so it scrolls with the document instead of holding still"
  else
    pass
  fi
}

kolk_commands_are_real() {
  local file="$1" bad
  bad=$(grep -o "<code>kolk [a-z][a-z-]*\|\`kolk [a-z][a-z-]*" "$SITE/$file" 2>/dev/null \
    | sed -e "s/.*kolk //" \
    | sort -u \
    | grep -vxE "sessions|serve|uninstall|update|help" || true)
  if [ -z "$bad" ]; then
    pass
  else
    fail "$file documents an unsupported outside-session command: $(echo $bad | tr '\n' ' ')"
  fi
}

# A page that says kolk lacks something has to be rewritten the day it is built.
# Nobody remembers to, so each denial is tied to the line of code that ends it:
# while that line is there, no public text may still make the denial. When the
# line itself moves, the check fails instead of quietly passing.
#
# stale_denial <source file> <line that proves it exists> <denial, ERE> <name>
stale_denial() {
  local source="$1" proof="$2" denial="$3" name="$4" page text found=""
  if ! grep -Fq -- "$proof" "$ROOT/$source"; then
    fail "$source no longer shows that kolk has $name; point this check at the code that does"
    return
  fi
  for page in "$ROOT/README.md" "$SITE/llms.txt" "$SITE"/*.html "$SITE"/*/*.html; do
    # One line of plain text, so a sentence is found across line breaks and tags.
    text="$(tr '\n' ' ' <"$page" | sed -e 's/<[^>]*>/ /g' -e 's/`//g' | tr -s ' ')"
    if printf '%s' "$text" | grep -Eiq -- "$denial"; then found="$found ${page#"$ROOT"/}"; fi
  done
  if [ -z "$found" ]; then pass; else fail "kolk has $name, and these still deny it:$found"; fi
}

og_image_present() {
  local file="$1"
  if grep -Fq 'content="https://kolkrabbi.francomichetti.com/og.png"' "$SITE/$file" 2>/dev/null; then
    pass
  else
    fail "$file has no og:image, so a shared link unfurls without a preview"
  fi
}

excludes() {
  local file="$1" pattern="$2" label="$3"
  local result
  if [ ! -f "$SITE/$file" ]; then
    fail "$label"
  elif grep -Eiq "$pattern" "$SITE/$file"; then
    fail "$label"
  else
    result=$?
    if [ "$result" -eq 1 ]; then pass; else fail "$label (invalid exclusion check)"; fi
  fi
}

provider_status() {
  local name="$1" want="$2" got
  got="$(grep -B3 -F ">$name</span>" "$SITE/index.html" | grep -o 'data-support="[a-z]*"' | tail -n 1)"
  if [ "$got" = "data-support=\"$want\"" ]; then pass; else fail "$name must be marked $want on the provider wall"; fi
}

last_section_is() {
  local file="$1" id="$2" found
  found="$(grep -Eo '<section[^>]+id="[^"]+"' "$SITE/$file" | tail -n 1)"
  if [[ "$found" == *"id=\"$id\""* ]]; then pass; else fail "$id must be the last main-content section"; fi
}

for file in index.html capabilities.html styles.css app.js logo.svg favicon.svg 404.html _headers robots.txt sitemap.xml llms.txt; do
  require_file "$file"
done

contains index.html '<html lang="en">' "index.html must declare its language"
contains index.html 'name="viewport"' "index.html must configure a mobile viewport"
contains index.html '<main' "index.html must have a semantic main region"
contains index.html '<link rel="canonical" href="https://kolkrabbi.francomichetti.com/">' "index.html has no canonical URL"
contains index.html 'Claude Code &amp; Codex CLI alternative</title>' "the title does not name the category kolk competes in"
contains index.html 'AI coding agent for the terminal' "the meta description does not say what kolk is"
contains index.html 'Ollama' "the hero does not name a local provider"
contains index.html 'One static binary under' "the landing page does not state the binary size"
contains index.html '11&nbsp;MiB, milliseconds to start' "the binary claim drifted from what check-budgets.sh measures"

# The size claim is made in seven places -- README.md and six site pages -- and
# before 2026-09-09 they all said "under 9 MB" about a binary that had grown to
# 9.07 MB. One number, checked in one place: README.md is the source, every
# site page must quote the same figure, and scripts/check-budgets.sh's measured
# baseline must actually be under it, so the claim cannot go stale without a
# gate going red (OPTIMIZATION_PLAN.md O12).
size_claims_agree() {
  local readme="$ROOT/README.md" mb budget_bytes claim_bytes page found
  mb="$(grep -oE 'static binary under [0-9]+ ?MiB' "$readme" | head -1 |
    grep -oE '[0-9]+' | head -1)"
  if [ -n "$mb" ]; then pass; else
    fail "README.md no longer states a binary size the site can be checked against"
    return
  fi

  found=0
  while IFS= read -r page; do
    while IFS= read -r claim; do
      found=1
	  if [[ "$claim" != *MiB ]]; then
	    fail "${page#"$SITE"/} has a stale MB size claim rather than measured MiB"
	    continue
	  fi
	  claim="$(printf '%s\n' "$claim" | grep -oE '[0-9]+')"
      if [ "$claim" = "$mb" ]; then pass; else
        fail "${page#"$SITE"/} says the binary is under $claim MiB while README.md says $mb MiB"
      fi
    done < <(grep -oE '[Uu]nder [0-9]+(&nbsp;| )(MB|MiB)' "$page")
  done < <(find "$SITE" -name '*.html' -o -name '*.txt' | sort)
  if [ "$found" = 1 ]; then pass; else
    fail "no site page states the binary size, so README.md's $mb MiB is unchecked"
  fi

  # The claim has to be true of the binary the budgets actually measure.
  budget_bytes="$(sed -n 's/^BIN_BASELINE=\([0-9]*\).*/\1/p' "$ROOT/scripts/check-budgets.sh" | head -1)"
  claim_bytes=$(( mb * 1024 * 1024 ))
  if [ -z "$budget_bytes" ]; then
    fail "scripts/check-budgets.sh has no BIN_BASELINE for the README claim to be checked against"
  elif [ "$budget_bytes" -lt "$claim_bytes" ]; then pass; else
    fail "README.md claims under $mb MiB while check-budgets.sh measured $budget_bytes bytes"
  fi
}
size_claims_agree
contains capabilities.html '<link rel="canonical" href="https://kolkrabbi.francomichetti.com/capabilities">' "capabilities.html has no canonical URL"
# MANY shipped 2026-09-06 (I27.7): the sessions view for a paired device, with git state.
contains capabilities.html '<span class="status-badge">Available now</span><span>MANY</span>' "the MANY card must say it ships"
not_contains capabilities.html 'is the next stretch of
            this road' "the MANY card's planned wording must be gone"
contains capabilities.html 'what source' "the MANY card must name source control"
contains capabilities.html 'sending a turn to another session from here is still to come' "the MANY card must say steering another session is not here"
# CLIENT shipped 2026-09-06 (I26.7): a paired browser's page, cookie-scoped, same-origin posts.
contains capabilities.html '<span class="status-badge">Available now</span><span>CLIENT</span>' "the CLIENT card must say it ships"
not_contains capabilities.html 'this section is a server waiting for a client' "the CLIENT card's planned wording must be gone"
contains capabilities.html 'never in a URL' "the CLIENT card must say the token is never in a URL"
contains capabilities.html 'The open surface is still exactly two routes.' "the CLIENT card must keep the ratchet's claim"
# MCP stdio shipped 2026-09-06 (G16.6): /mcp, the budget fit, one server per rule.
contains capabilities.html '<span class="status-badge">Available now</span><span>MCP</span>' "the MCP card must say it ships"
not_contains capabilities.html 'transports themselves are still to come' "the MCP card's planned wording must be gone"
contains capabilities.html 'loads the tools that fit under' "the MCP card must name the budget fit"
contains capabilities.html 'search-and-load bridge for large servers are still to come' "the MCP card must say what is not here"
# THEME shipped 2026-09-06: three looks, NO_COLOR still wins, appearance only.
contains capabilities.html '<span class="status-badge">Available now</span><span>THEME</span>' "the THEME card must say it ships"
not_contains capabilities.html 'Multiple terminal themes and a quieter' "the THEME card's planned wording must be gone"
contains capabilities.html 'still wins over every theme' "the THEME card must keep NO_COLOR first"
contains capabilities.html 'A theme changes appearance only' "the THEME card must promise appearance only"
# SECRETS shipped with V05.S (2026-09-06): the chain, --why, the opt-in keychain.
contains capabilities.html '<span class="status-badge">Available now</span><span>SECRETS</span>' "the SECRETS card must say it ships"
not_contains capabilities.html 'is settled design that is not built yet' "the SECRETS card's designed wording must be gone"
contains capabilities.html 'the macOS login keychain is opt-in per key' "the SECRETS card must say the keychain is opt-in"
contains capabilities.html 'buys nothing against code running as you' "the SECRETS card must make only the claim plan 05 allows"
# DETECT shipped with V35.1 (2026-09-05): the taxonomy, the cooldown registry, the event, /doctor.
contains capabilities.html '<span class="status-badge">Available now</span><span>DETECT</span>' "the DETECT card must say it ships"
not_contains capabilities.html 'refusal remain distinct. Reset times and cooldown scope are preserved when available' "the DETECT card's designed wording must be gone"
contains capabilities.html 'cooldown is remembered per session and per account' "the DETECT card must name the remembered cooldown"
# SAFE DEFAULT and AUTO shipped with V35.6 (2026-09-06): mode off by default, free only if listed, ask once.
contains capabilities.html '<span class="status-badge">Available now</span><span>SAFE DEFAULT</span>' "the SAFE DEFAULT card must say it ships"
not_contains capabilities.html 'Kolkrabbi will ask
            before continuing with a free model' "the SAFE DEFAULT card's planned wording must be gone"
contains capabilities.html 'A free' "the SAFE DEFAULT card must state the free rule"
contains capabilities.html 'model never continues a run unless you listed it' "the SAFE DEFAULT card must state the free rule in full"
contains capabilities.html '<span class="status-badge">Available now</span><span>AUTO</span>' "the AUTO card must say it ships"
not_contains capabilities.html 'An opt-in policy will follow the same visible eligibility' "the AUTO card's planned wording must be gone"
contains capabilities.html 'Silent auto-switching is never the default.' "the AUTO card must keep its promise"
# CHAIN shipped with V35.4 (2026-09-06): /continue walks the equivalents, skipping what is cooling.
contains capabilities.html '<span class="status-badge">Available now</span><span>CHAIN</span>' "the CHAIN card must say it ships"
not_contains capabilities.html 'The continuation chain will consider eligible subscription and metered backends' "the CHAIN card's planned wording must be gone"
contains capabilities.html 'skipping whatever is cooling' "the CHAIN card must say cooling hops are skipped"
# RECOMMEND shipped with V35.3 (2026-09-06): the block after a limit, equivalence by rung.
contains capabilities.html '<span class="status-badge">Available now</span><span>RECOMMEND</span>' "the RECOMMEND card must say it ships"
not_contains capabilities.html 'Kolkrabbi will preserve the turn, say which backend stopped' "the RECOMMEND card's planned wording must be gone"
contains capabilities.html 'the best equivalent among your configured options with the command that applies it' "the RECOMMEND card must name the block"
contains capabilities.html 'Nothing is applied for you.' "the RECOMMEND card must say nothing is applied"
# PAUSE shipped with V35.2 (2026-09-05): the card says so, its planned wording is gone, and it names
# the two facts a reader needs — the resume is automatic and it spends nothing to wait.
contains capabilities.html '<span class="status-badge">Available now</span><span>PAUSE</span>' "the PAUSE card must say it ships"
not_contains capabilities.html 'If no eligible backend remains, the session pauses with reset information' "the PAUSE card's planned wording must be gone"
contains capabilities.html 'resumes on its own when the limit lifts' "the PAUSE card must say the resume is automatic"
contains capabilities.html 'spending no tokens to wait' "the PAUSE card must say the wait is free"
contains index.html 'https://kolkrabbi.francomichetti.com/install.sh' "install URL drifted"
contains index.html 'kolk has no OpenRouter API key yet, so cloud models cannot answer.' "first-run guidance must match the CLI"
contains index.html '/key adds it here (it asks for the key, hidden).' "first-run guidance must use hidden key entry"
contains index.html 'Or start locally, without a key: kolk -m ollama/qwen2.5-coder:7b' "first-run guidance must include the keyless local path"
contains index.html '<code class="key-command"><span class="prompt" aria-hidden="true">❯</span> /key</code>' "hidden API-key entry is not in the run step"
contains index.html '<code class="use-command"><span class="prompt" aria-hidden="true">$</span> kolk</code>' "use step must contain only the final kolk command"
contains index.html 'Installer ships with v1.4.0' "current installer release status is missing"
contains index.html '"softwareVersion": "1.4.0"' "structured data version drifted from the installer release"
contains index.html 'https://github.com/onembyte/kolkrabbi' "GitHub link is wrong"
contains index.html 'Apache-2.0 License' "license link or label does not match LICENSE"
contains index.html 'Chat, code, and agent' "landing page does not name all three modes"
contains index.html 'Three modes' "landing page does not present the three-mode surface"
contains index.html 'agent for longer work' "landing page does not explain when to use agent mode"
contains index.html 'class="nav-button" href="/capabilities"' "landing page has no capabilities navbar button"
excludes index.html 'href="/capabilities\.html"' "internal links must use the canonical URL, not the one that 308s"
contains index.html 'id="install-command"' "install command has no copy target"
contains index.html 'class="copy-button" type="button" data-copy-target="install-command"' "install command has no copy button"
# Homebrew is a first-class way in, and a first-class way to update, with its
# own copy buttons: not a footnote under the curl line.
contains index.html 'id="brew-install-command">brew install onembyte/tap/kolk' "the Homebrew install command is not a copyable step"
contains index.html 'data-copy-target="brew-install-command"' "the Homebrew install command has no copy button"
contains index.html 'id="brew-upgrade-command">brew upgrade kolk' "the Homebrew upgrade command is not a copyable step"
contains index.html 'data-copy-target="brew-upgrade-command"' "the Homebrew upgrade command has no copy button"
contains index.html '<span class="step-label">Update</span>' "the install steps have no update step"
contains index.html '/update' "the update step does not name the in-session command"
contains app.js 'querySelectorAll("[data-copy-target]")' "the copy controller serves only the first button"
contains index.html 'class="copy-icon" viewBox="0 0 16 16" aria-hidden="true" focusable="false"' "copy button has no decorative copy icon"
contains index.html 'id="copy-status" role="status" aria-live="polite"' "copy result is not announced accessibly"
contains index.html '<script src="app.js" defer></script>' "landing page does not load the local copy controller"
# The animated terminal (V36.3): a replay of an agent-mode run in kolk's own words,
# no image, no external asset, static final frame without script or motion.
contains index.html 'class="showcase"' "the landing page lost the animated terminal section (V36.3)"
contains index.html 'data-show=' "the animated terminal has no scene length for the replay controller"
contains index.html '◆ plan (4 tasks):' "the animated terminal does not print the plan the way kolk does"
contains index.html 'agent [4/4] · claude-fable · medium' "the animated terminal does not draw agent rows the way kolk does"
contains index.html 'each writer in its own tree, landed when it finishes' "the animated terminal does not say where writers run"
contains index.html 'landing its changes' "the animated terminal never lands a tree"
contains styles.css '.showcase' "the animated terminal has no styles"
contains styles.css '@keyframes reveal' "the animated terminal has no reveal keyframe"
contains app.js 'data-show' "app.js does not drive the animated terminal's replay"
contains app.js 'prefers-reduced-motion' "the replay controller ignores reduced motion"
excludes index.html 'parallel subagents|subagents in parallel|at once' "landing page inaccurately claims parallel orchestration"
script_tags_are_safe index.html
json_ld_parses index.html
contains index.html '"@type": "SoftwareApplication"' "landing page has no machine-readable software identity"
excludes index.html "<(script|img)[^>]+src=[\"']https?://" "landing page loads an external script or image"
excludes index.html "<link[^>]+rel=[\"'](stylesheet|icon|preload|prefetch|preconnect|manifest)[\"'][^>]*href=[\"']https?://" "landing page loads an external stylesheet, icon or font"
excludes index.html "<link[^>]+href=[\"']https?://[^\"']*[\"'][^>]*rel=[\"'](stylesheet|icon|preload|prefetch|preconnect|manifest)" "landing page loads an external stylesheet, icon or font"
excludes index.html "style=[\"']" "styles must stay in styles.css for a strict CSP"

contains index.html 'id="providers"' "landing page has no provider wall"
contains index.html 'class="provider-wall"' "provider wall markup is missing"
contains index.html '<span class="provider-mark" aria-hidden="true"><svg viewBox="0 0 24 24"' "provider marks must be inline SVG, not fetched images, for a strict CSP"
# A tile is a promise. Live means an adapter exists in this repository today;
# planned providers on docs/plan/24-subscription-provider-matrix.md stay dim.
provider_status OpenRouter live
provider_status Anthropic live
provider_status Ollama live
provider_status LiteLLM live
provider_status vLLM live
provider_status OpenAI live
# The wall says each vendor's status in the disposition's own word (V34.4c.4):
# chosen (a keyed client exists, no live key has proven it), investigating
# (the access path is not settled), deferred (past v1 by the owner's decision).
provider_status Google chosen
provider_status xAI chosen
provider_status Perplexity investigating
provider_status Mistral deferred
provider_status DeepSeek deferred
provider_status Qwen deferred
provider_status Cohere deferred
not_contains index.html 'No adapter yet' "the wall still says 'no adapter yet' where the record says chosen, investigating or deferred"
contains index.html 'Dimmed says where the rest stand, in the words of the record' "the wall's lede no longer explains dimmed in the record's words"
not_contains index.html 'Perplexity Pro, by native API key' "the wall claims Perplexity Pro grants API access; nothing read says so"
not_contains index.html '<span class="provider-route">Gemini Free · AI Pro · AI Ultra</span>' "the Google row names consumer plans as the route; the supported path is the Gemini API key"
# GitHub went live on 2026-09-06: the Copilot CLI handover answered a turn on the Free plan.
provider_status GitHub live
not_contains index.html 'Copilot Pro, if its terms permit a handover' "the GitHub row's planned wording must be gone"
contains index.html 'via the copilot CLI' "the GitHub row must name the copilot CLI handover"
contains llms.txt 'GitHub Copilot (Free through Enterprise) is a third handover' "llms.txt must name the Copilot handover"
not_contains llms.txt 'Cohere and GitHub Copilot have no direct' "llms.txt must not still list Copilot among the missing adapters"

# The checks above are written by hand, which means a provider added to the
# repository could sit there unlisted while every one of them still passed.
# This derives the expected set from internal/provider/plans.go instead: every
# provider kolk knows a plan for must have a tile, so the wall cannot silently
# fall behind the code.
#
# The mapping is display names, because a wall reads "Anthropic" and a table
# says "anthropic"; anything new must be added here on purpose, which is the
# point — a provider arriving in the repo should make somebody decide what the
# page says about it.
# A plain list rather than an associative array: macOS ships bash 3.2, which
# has no `declare -A`, and under `set -u` it failed as "anthropic: unbound
# variable" — so this guard passed in CI on Linux and could not run at all on
# the machine the releases are cut from.
provider_tiles="anthropic=Anthropic openai=OpenAI google=Google xai=xAI
perplexity=Perplexity mistral=Mistral deepseek=DeepSeek qwen=Qwen
cohere=Cohere github=GitHub ollama=Ollama"

tile_for() {
  local wanted="$1" pair
  for pair in $provider_tiles; do
    if [ "${pair%%=*}" = "$wanted" ]; then
      printf '%s\n' "${pair#*=}"
      return 0
    fi
  done
  return 1
}

while read -r provider; do
  tile="$(tile_for "$provider" || true)"
  if [ -z "$tile" ]; then
    fail "internal/provider/plans.go knows the provider $provider, which has no tile on the wall and no name mapped for it"
    continue
  fi
  contains index.html "provider-name\">$tile<" "$provider is in plans.go but has no tile on the provider wall"
done < <(grep -oE '\{Provider: "[a-z]+"' "$ROOT/internal/provider/plans.go" | sed 's/.*"\([a-z]*\)"/\1/' | sort -u)

contains capabilities.html '<html lang="en">' "capabilities page must declare its language"
contains capabilities.html 'name="viewport"' "capabilities page must configure a mobile viewport"
contains capabilities.html '<main id="content">' "capabilities page must have a semantic main region"
contains capabilities.html 'class="nav-button" href="/capabilities" aria-current="page"' "capabilities navbar state is missing"
contains capabilities.html 'Available now' "capability status legend is missing the working state"
contains capabilities.html 'Designed, not shipped' "capability status legend is missing the designed state"
contains capabilities.html 'Planned' "capability status legend is missing the planned state"
contains capabilities.html 'data-status="available"' "catalog has no available capability rows"
contains capabilities.html 'data-status="designed"' "catalog has no designed capability rows"
contains capabilities.html 'data-status="planned"' "catalog has no planned capability rows"

# A capability claimed here has to be one the binary has. These four shipped on
# 2026-08-27 and the page says so, which makes each line a promise the suite is
# responsible for. MCP is deliberately still Planned: its permission rules and
# schema budget exist, its transports do not.
contains capabilities.html '>LOOP GUARD<' "catalog does not mention the doom-loop guard"
contains capabilities.html '>DOCTOR<' "catalog does not mention kolk doctor and --debug"
contains capabilities.html '>COMMANDS<' "catalog does not mention markdown commands"
contains capabilities.html '>HOOKS<' "catalog does not mention hooks and their confirmation"
# Until 2026-09-06 MCP was pinned as not shipped (only its rules and budget were). The stdio
# transport shipped as G16.6; the card now says so and names what remains (HTTP, the bridge).
contains capabilities.html '<span class="status-badge">Available now</span><span>MCP</span>' "MCP shipped over stdio on 2026-09-06 and the card must say so"

# The reach section is a server surface with no first-party client, and it read
# as a phone app until someone said so. These two lines keep the distinction:
# the missing half must stay named, and the answer-a-prompt card must not
# describe a device experience that does not exist.
contains capabilities.html '>CLIENT<' "the missing remote client is not named, so the reach section reads as a finished feature"
excludes capabilities.html 'A paired device follows the live event stream' "the reach section describes a device experience that has no client"
for section in working access continuity workflows safety interfaces reach videos; do
  contains capabilities.html "id=\"$section\"" "capabilities page is missing the $section section"
done
contains capabilities.html 'Chat, code, and agent modes' "catalog does not cover all three modes"
contains capabilities.html 'OpenRouter works today' "catalog does not distinguish the working model path"
contains capabilities.html 'supported API key' "catalog does not cover provider-agnostic key onboarding"
contains capabilities.html 'Claude Agent subscription' "catalog does not cover Claude subscription sign-in"
contains capabilities.html 'Codex subscription' "catalog does not cover Codex subscription sign-in"
contains capabilities.html 'same Kolkrabbi session' "catalog does not cover cross-backend session continuity"
contains capabilities.html 'subscription limit' "catalog does not cover subscription-cap handling"
contains capabilities.html 'best-rated eligible configured model' "catalog does not define the continuation choice"
contains capabilities.html 'Ask before free fallback' "catalog does not state the safe free-fallback default"
contains capabilities.html 'Automatic switching' "catalog does not state the opt-in automatic policy"
contains capabilities.html 'Themes' "catalog does not cover theme choices"
contains capabilities.html 'Orchestrated agent runs' "catalog does not cover the shipped orchestrator"
contains capabilities.html 'each writing task gets a git worktree of its own' "AGENTS card no longer says writers run in their own trees (plan 36)"
not_contains capabilities.html 'Worktree isolation and a dedicated critic are still planned' "AGENTS card still calls worktree isolation planned"
# Self-update shipped as U0.2a-d and was the one capability the catalog forgot,
# found by an audit comparing `kolk help` against the page rather than trusting
# the release checkpoint that said the two were in line.
contains capabilities.html '/update' "catalog does not cover self-update"
# v1.3.0: the outside-session surface closed to four commands, every vendor's models are mapped
# before they are offered, the selected model is a ceiling with a printed lane, and delegated
# children declare their network. Each is a promise the page makes and the binary keeps.
contains capabilities.html '>DISCOVERY<' "catalog does not cover vendor model discovery"
contains capabilities.html '>LANE<' "catalog does not cover the ceiling lane"
contains capabilities.html '>NETWORK<' "catalog does not cover delegated network policy"
contains capabilities.html 'Commands inside and outside' "catalog does not describe the command surfaces"
excludes capabilities.html '<code>kolk key' "catalog still teaches the retired outside-session key verb"
contains capabilities.html '<code>kolk update' "catalog does not teach the outside-session update verb"
contains capabilities.html 'Careful long-running progression' "catalog does not cover the saga loop"
contains capabilities.html 'Permission rules and path jail' "catalog does not cover permission rules"
contains capabilities.html 'Local model dashboard' "catalog does not cover the local dashboard"
contains capabilities.html 'Attachable local service' "catalog does not cover the event service"
contains capabilities.html 'One revocable token per device' "catalog does not cover per-device tokens"
# The uninstall path and the question picker shipped in v1.2.17 and v1.2.16. The
# first is pinned because someone looking for it is usually already frustrated
# and will not go hunting; the second because a capability nobody is told about
# is one the product does not have, which is the mistake v1.2.15 made by
# shipping the picker with nothing inviting the model to use it.
contains index.html 'kolk uninstall' "the install steps do not say how to leave"
contains index.html 'kolk uninstall --keep-data' "the uninstall step does not say how to keep a key for a reinstall"
contains capabilities.html 'Leaving is one command too' "catalog does not cover uninstall"
contains capabilities.html 'A question you answer by picking' "catalog does not cover the question picker"
# Six, not five: ask_user joined the tool set and the schema of every tool is
# sent on every request of every turn, so the count is a cost the page states.
contains capabilities.html 'Six focused tools' "catalog miscounts the tools it sends"
excludes capabilities.html 'Five focused tools' "catalog still claims the pre-ask_user tool count"
excludes capabilities.html 'yolo' "catalog names a permission surface that no longer exists"
contains capabilities.html 'data-language="en"' "English explainer slot is missing"
contains capabilities.html 'data-language="es"' "Spanish explainer slot is missing"
contains capabilities.html 'English explainer' "English explainer label is missing"
contains capabilities.html 'Explicación en español' "Spanish explainer label is missing"
contains capabilities.html 'Coming soon' "video placeholders are not honest about availability"
contains capabilities.html 'Próximamente' "Spanish video placeholder is not honest about availability"
last_section_is capabilities.html videos
excludes capabilities.html 'claude code' "catalog ships the prohibited Claude Code product or feature name"
excludes capabilities.html '<script[^>]*src=' "capabilities page must not ship JavaScript"
excludes capabilities.html '<(iframe|video|source)([ >])' "capabilities page ships media before real sources exist"
excludes capabilities.html "<(script|img)[^>]+src=[\"']https?://" "capabilities page loads an external script or image"
excludes capabilities.html "<link[^>]+rel=[\"'](stylesheet|icon|preload|prefetch|preconnect|manifest)[\"'][^>]*href=[\"']https?://" "capabilities page loads an external stylesheet, icon or font"
excludes capabilities.html "<link[^>]+href=[\"']https?://[^\"']*[\"'][^>]*rel=[\"'](stylesheet|icon|preload|prefetch|preconnect|manifest)" "capabilities page loads an external stylesheet, icon or font"
excludes capabilities.html "style=[\"']" "capabilities styles must stay in styles.css for a strict CSP"

contains styles.css '--violet:' "purple palette token is missing"
contains styles.css '.nav-button' "capabilities navbar button style is missing"
contains styles.css '.copy-button' "install copy button style is missing"
contains styles.css '.copy-icon' "install copy icon style is missing"
contains styles.css '.command-row' "install command/button layout is missing"
contains styles.css '.key-command' "run-step key command layout is missing"
contains styles.css '.status-badge' "capability status style is missing"
contains styles.css '.video-grid' "bilingual video layout style is missing"
contains styles.css '.provider-wall' "provider wall layout style is missing"
contains styles.css ':not([data-support="live"])' "providers that are not live have no dimmed style"
contains styles.css '[data-support="chosen"]' "a chosen provider has no state style of its own"
contains styles.css '@media (max-width:' "responsive layout rule is missing"
contains styles.css ':focus-visible' "keyboard focus style is missing"
contains styles.css 'prefers-reduced-motion' "reduced-motion support is missing"
background_is_fixed
contains styles.css 'background-size: auto, 48px 48px, 48px 48px;' "the fixed background layer lost its per-layer sizing, so the glow tiles"
contains styles.css 'body::before {' "the fixed background layer is gone"
excludes styles.css "@import|url\\([\"']?https?://" "CSS loads an external dependency"

contains app.js 'navigator.clipboard.writeText' "copy controller does not use the Clipboard API"
contains app.js 'document.execCommand("copy")' "copy controller has no compatibility fallback"
contains app.js 'Command copied to clipboard.' "copy controller has no accessible success message"
excludes app.js 'https?://|eval\(|innerHTML' "copy controller uses an unsafe or external primitive"

contains logo.svg 'role="img"' "logo needs an image role"
contains logo.svg 'aria-labelledby=' "logo needs an accessible name"
contains logo.svg 'shape-rendering="crispEdges"' "logo is not explicitly pixel-rendered"
contains logo.svg '#a78bfa' "logo is missing the purple highlight"
contains favicon.svg '<svg' "favicon must be an SVG"

for header in Content-Security-Policy X-Frame-Options X-Content-Type-Options Referrer-Policy Permissions-Policy Strict-Transport-Security; do
  contains _headers "$header:" "_headers is missing $header"
done
script_tags_are_safe capabilities.html
json_ld_parses capabilities.html
contains capabilities.html '"@type": "WebPage"' "capabilities page has no machine-readable page identity"

require_file "compare/index.html"
for page in compare/claude-code.html compare/codex-cli.html compare/opencode.html; do
  require_file "$page"
  contains "$page" '<html lang="en">' "$page must declare its language"
  contains "$page" 'name="viewport"' "$page must configure a mobile viewport"
  contains "$page" '<main id="content">' "$page must have a semantic main region"
  contains "$page" '<link rel="canonical"' "$page has no canonical URL"
  contains "$page" 'Kolkrabbi<br>vs ' "$page does not name what it compares against"
  contains "$page" '<time datetime="2026-09-03">' "$page does not date the facts it asserts"
  contains "$page" 'class="compare-table"' "$page has no side-by-side table"
  contains "$page" 'class="compare-scroll"' "$page table must scroll inside its own box, not the page"
  behind_comes_first "$page"
  kolk_commands_are_real "$page"
  script_tags_are_safe "$page"
  json_ld_parses "$page"
  excludes "$page" "<(script|img)[^>]+src=[\"']https?://" "$page loads an external script or image"
  excludes "$page" "style=[\"']" "$page styles must stay in styles.css for a strict CSP"
done
contains compare/index.html '<link rel="canonical"' "the comparison hub has no canonical URL"
script_tags_are_safe compare/index.html
json_ld_parses compare/index.html
contains index.html 'href="/compare/"' "the landing page does not link to the comparisons"
contains styles.css '.compare-table' "comparison table style is missing"
contains styles.css '.compare-scroll' "comparison table has no horizontal scroll container"

require_file "og.png"
require_file "favicon.ico"
require_file "apple-touch-icon.png"
contains _headers '/favicon.ico' "_headers has no policy for the .ico fallback"
contains _headers '/apple-touch-icon.png' "_headers has no policy for the Apple touch icon"
contains index.html 'rel="apple-touch-icon"' "pages do not declare an Apple touch icon, so iOS requests one that 404s"
while IFS= read -r html; do
  og_image_present "${html#"$SITE"/}"
done <<EOF
$(find "$SITE" -name '*.html' ! -name '404.html' | sort)
EOF
contains _headers '/og.png' "_headers has no policy for the link-preview card"
for page in local-ai-coding-agent.html ollama-coding-agent.html openrouter-coding-agent.html; do
  require_file "$page"
  contains "$page" '<html lang="en">' "$page must declare its language"
  contains "$page" 'name="viewport"' "$page must configure a mobile viewport"
  contains "$page" '<main id="content">' "$page must have a semantic main region"
  contains "$page" '<link rel="canonical"' "$page has no canonical URL"
  contains "$page" '<time datetime="2026-09-04">' "$page does not date the commands it teaches"
  kolk_commands_are_real "$page"
  script_tags_are_safe "$page"
  json_ld_parses "$page"
  excludes "$page" "<(script|img)[^>]+src=[\"']https?://" "$page loads an external script or image"
  excludes "$page" "style=[\"']" "$page styles must stay in styles.css for a strict CSP"
done
# The subscriptions pages (2026-09-06): the exact question a cold ChatGPT test asked in Spanish
# and got OpenCode for — "algo como claude code pero que acepte más suscripciones".
for page in subscriptions.html es/suscripciones.html; do
  require_file "$page"
  contains "$page" 'name="viewport"' "$page must configure a mobile viewport"
  contains "$page" '<main id="content">' "$page must have a semantic main region"
  contains "$page" '<link rel="canonical"' "$page has no canonical URL"
  contains "$page" 'hreflang="es"' "$page must link its Spanish twin"
  contains "$page" 'hreflang="en"' "$page must link its English twin"
  contains "$page" '<time datetime="2026-09-06">' "$page does not date the claims it makes"
  contains "$page" 'OpenCode' "$page must name OpenCode honestly as another agent that connects a subscription"
  kolk_commands_are_real "$page"
  script_tags_are_safe "$page"
  json_ld_parses "$page"
  excludes "$page" "<(script|img)[^>]+src=[\"']https?://" "$page loads an external script or image"
  excludes "$page" "style=[\"']" "$page styles must stay in styles.css for a strict CSP"
done
contains subscriptions.html '<html lang="en">' "the English subscriptions page must declare its language"
contains es/suscripciones.html '<html lang="es">' "the Spanish subscriptions page must declare its language"
contains subscriptions.html 'more than one subscription' "the subscriptions page must say the words of the question"
contains es/suscripciones.html 'más de una suscripción' "the Spanish page must say the words of the question"
contains index.html 'href="/subscriptions"' "the landing page does not link to the subscriptions page"
# The routing claim (2026-09-06): the mechanism as the code has it, never a superlative.
contains index.html 'the trivial ones to the cheapest rung' "the landing page must state the routing mechanism"
contains subscriptions.html 'The frontier model runs only the hard steps.' "the subscriptions page must carry the routing claim"
contains subscriptions.html "87% of the run's tokens ran below the top rung" "the measured routing number (V36.0) left the subscriptions page"
contains subscriptions.html 'One run, from kolk' "the measured number must say it is one run"
contains es/suscripciones.html 'El 87% de los tokens de la corrida' "the measured routing number (V36.0) left the Spanish subscriptions page"
contains es/suscripciones.html 'hace solo los pasos difíciles' "the Spanish page must carry the routing claim"
excludes index.html 'most efficient|the cheapest way|fewest tokens' "the landing page must not claim a superlative nobody measured"
excludes subscriptions.html 'most efficient|the cheapest way|fewest tokens' "the subscriptions page must not claim a superlative nobody measured"
contains sitemap.xml '/subscriptions</loc>' "the sitemap lacks the subscriptions page"
contains sitemap.xml '/es/suscripciones</loc>' "the sitemap lacks the Spanish subscriptions page"
contains llms.txt 'More than one subscription at once' "llms.txt must lead with the subscriptions hook"
contains local-ai-coding-agent.html 'installs Ollama only when you ask' "the local guide must say when kolk installs a runtime, and that it is never by itself"
contains local-ai-coding-agent.html 'It never goes looking on your network' "the local guide must say kolk probes only what it is told to"
contains local-ai-coding-agent.html '/localia add &lt;name&gt; &lt;host:port&gt;' "the local guide does not show how to add a machine (plan 37)"
contains local-ai-coding-agent.html 'A machine that is not this one' "the local guide does not cover a LAN or Tailscale endpoint"
not_contains local-ai-coding-agent.html 'It only ever probes 127.0.0.1:11434' "the local guide still claims kolk probes one address only"
contains ollama-coding-agent.html '127.0.0.1:11434' "the Ollama guide must state the literal address kolk probes"
contains index.html 'href="/local-ai-coding-agent"' "the landing page does not link to the local-model guide"
contains styles.css '.walkthrough' "walkthrough layout style is missing"
contains styles.css '.snippet' "walkthrough code-snippet style is missing"

require_file "benchmarks.html"
contains benchmarks.html '<link rel="canonical" href="https://kolkrabbi.francomichetti.com/benchmarks">' "benchmarks page has no canonical URL"
contains benchmarks.html '0/6' "benchmarks page lost its result table"
contains benchmarks.html '<em>(ours)</em>' "the benchmark page must mark which harness is ours"
contains benchmarks.html 'null result' "the benchmark page must say the pilot is a null result"
contains benchmarks.html 'kolkbench-tasks-v1' "benchmarks page does not cite the pre-registration tag"
script_tags_are_safe benchmarks.html
json_ld_parses benchmarks.html
kolk_commands_are_real benchmarks.html
excludes benchmarks.html "style=[\"']" "benchmarks styles must stay in styles.css for a strict CSP"
contains index.html 'href="/benchmarks"' "the landing page does not link to the benchmarks"
contains ollama-coding-agent.html '0 of 18' "the Ollama walkthrough no longer states the measured small-model result"
contains llms.txt '/benchmarks' "llms.txt does not point at the benchmarks"

contains robots.txt 'Sitemap: https://kolkrabbi.francomichetti.com/sitemap.xml' "robots.txt does not point crawlers at the sitemap"
sitemap_covers_pages
kolk_commands_are_real llms.txt
kolk_commands_are_real index.html
kolk_commands_are_real capabilities.html
for page in compare/claude-code.html compare/codex-cli.html compare/opencode.html; do
  contains "$page" 'expects a gateway key' "$page sells the subscription backends without the gateway-key caveat the README states"
done
contains index.html 'brew install onembyte/tap/kolk' "the landing page does not offer the Homebrew tap"
contains llms.txt 'brew install onembyte/tap/kolk' "llms.txt does not offer the Homebrew tap"
if [ -x "$ROOT/scripts/update-homebrew-tap.sh" ]; then pass; else fail "the Homebrew formula generator is missing or not executable"; fi
contains llms.txt 'gateway (OpenRouter) key' "llms.txt omits the gateway-key requirement"
contains llms.txt 'What it does not have yet' "llms.txt omits the limitations, which is what makes it trustworthy"
contains llms.txt 'No skills, no LSP. The execution sandbox is opt-in (`/sandbox on`) and off by default.' "llms.txt limitation list drifted from the README"
stale_denial internal/cli/slash.go '{"mcp", "add <name> <command>' \
  'no mcp|does not mcp|mcp not yet|you need lsp or mcp' "MCP tool servers over stdio"
stale_denial internal/checkpoint/shadow.go 'OpenShadow(ctx, filepath.Join(s.dir, "shadow.git"), workTree)' \
  'bash (tool )?(changes )?(are not|aren.{1,3}t) (tracked|checkpointed)|shell commands not checkpointed' "snapshots of what bash changes in a git repository"
stale_denial internal/cli/run.go 'shell.NewWorktreeIsolator(d.Worktrees())' \
  'shar(e|ing) (the|one) working tree|no worktree isolation|worktree isolation and a dedicated critic' "a git worktree for each writing subagent"
stale_denial internal/serve/client.go 'action="/v1/client/turn"' \
  'cannot yet send a turn|watch a session and answer its' "a page a paired device sends turns from"
stale_denial internal/cli/slash.go '{"localia", "[setup |' \
  'never installs (one|ollama)|does not install ollama' "a command that installs Ollama"
stale_denial internal/paths/paths.go 'filepath.Join(d.Data, "stats.jsonl")' \
  '\.config/kolk/(stats|sessions)' "its records in the data directory"
stale_denial internal/cli/cli.go 'every planned task stays in the run' \
  'how wide the agent|wider agent' "an effort dial that leaves the plan's width alone"
contains capabilities.html 'OS-level execution sandbox, opt-in' "capabilities page lost the sandbox row"
contains capabilities.html 'Landlock on Linux' "capabilities sandbox row does not name the Linux enforcer"
not_contains llms.txt 'no general execution sandbox' "llms.txt still denies the sandbox that shipped 2026-09-05"
not_contains compare/codex-cli.html 'no OS-level sandbox' "codex compare page still denies the sandbox that shipped 2026-09-05"
not_contains compare/claude-code.html 'no OS-level sandbox' "claude-code compare page still denies the sandbox that shipped 2026-09-05"
contains _headers '/llms.txt' "_headers has no plain-text policy for llms.txt"

contains _headers '/install.sh' "_headers has no installer-specific policy"
contains _headers 'Cache-Control: no-store' "installer must not be cached across releases"
contains _headers 'Content-Type: text/plain; charset=utf-8' "installer MIME policy is missing"
contains _headers "script-src 'self'" "CSP does not allow only the local copy controller"
contains _headers 'max-age=31536000; includeSubDomains' "HSTS is present but not for a year across subdomains"
excludes _headers 'Strict-Transport-Security:.*preload' "HSTS preload is a one-way submission and is deliberately not set"

contains_deploy_doc '| Production branch | `main` |' "Pages production branch is not documented"
contains_deploy_doc '| Build command | `exit 0` |' "Pages build command is not documented"
contains_deploy_doc '| Build output directory | `site` |' "Pages output directory is not documented"
contains_deploy_doc 'kolkrabbi.francomichetti.com' "custom hostname is not documented"
contains_deploy_doc 'wildcard multitenant fallback' "wildcard fallback ownership is not documented"
contains_deploy_doc 'must remain unchanged' "wildcard preservation rule is not documented"
contains_deploy_doc 'TrueNAS multitenant origin' "TrueNAS wildcard origin is not documented"
contains_deploy_doc 'Do not begin by manually creating a CNAME' "safe custom-domain ordering is missing"

if [ "$failures" -ne 0 ]; then
  printf 'site: %d/%d checks failed\n' "$failures" "$checks" >&2
  exit 1
fi
printf 'site: %d checks passed\n' "$checks"
