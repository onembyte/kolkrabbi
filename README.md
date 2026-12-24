# Kolkrabbi

**Chat, code, and ordered agents in one fast CLI — any model, any provider,
with a 100% local rating dashboard.**

Kolkrabbi (binary: **`kolk`**) is an open-source, model-agnostic AI coding agent
for the terminal — an alternative to Claude Code and Codex CLI that works with
**several subscriptions in one session**: *your own* Claude Pro/Max, ChatGPT
Plus/Pro (Codex) and GitHub Copilot, each through that vendor's own CLI with no
API key; any model on [OpenRouter](https://openrouter.ai); or a local model on
Ollama, vLLM, or any OpenAI-compatible endpoint. When one plan hits its limit,
Kolkrabbi pauses and resumes by itself, or at a proven safe boundary continues on your next subscription
([how](https://kolkrabbi.francomichetti.com/subscriptions)).

Think Claude Code, but: separate chat, code, and agent modes, an effort dial that
selects *which model* and reasoning/tool budgets instead of just thinking tokens, and
every call tracked locally so you learn which models actually earn their cost.

Go, two dependencies, a single static binary under 11 MiB, milliseconds to start.

```bash
curl -fsSL https://kolkrabbi.francomichetti.com/install.sh | sh   # macOS and Linux
kolk                                                              # starts a session when credentials are available
```

*Kolkrabbi* is Icelandic for octopus — *kol* ("coal") + *krabbi* ("crab").
Fitting: roughly two-thirds of an octopus's neurons live in its arms. Many
arms, one small terminal, and many model providers within reach.

## The three modes

```
/mode chat    plain conversation, no tools — cheap and instant
/mode code    the coding loop: read/write/edit files, run commands,
              iterate until done (Claude-Code style)
/mode agent   orchestration: plan the work as tasks with real
              dependencies, route each one to a model slot, run the
              independent ones concurrently, then synthesize one answer
```

Code is the default, so plain `kolk` is ready for file and command work. Switch
to chat when you want a tool-free conversation, or agent when a longer task
benefits from decomposition and isolated working contexts.

## The effort dial

```
/effort low | medium | high | max | ultra
```

In the interactive TUI, bare `/mode`, `/effort`, `/permissions`, `/sandbox`,
and `/theme` open searchable pickers with the current choice selected. Type to
filter and use Up/Down and Enter to choose. Esc clears a filter first, then
closes the picker. Explicit commands such as `/effort high` still work; the
plain REPL keeps its status output.
Other commands with multiple actions offer the same picker. When a choice needs
more information, Kolk places a partial command in the input box for you to
finish; selecting it does not run the action. Single-action commands run directly.

`ultrathink` scales thinking on one vendor's model. Kolkrabbi's effort scales
across providers: each level maps to a model tier you choose, and it also sets
the tool-round limit per turn and the shell timeout. The planner keeps every task;
independent tasks run with bounded concurrency (three by default), rather than
being truncated by effort. `ultra` is the fifth rung above `max`; it is also how a vendor's own
`ultra` is reached. The older `quick/standard/deep` words and the numbers
`1..5` are still accepted.

```
/config set-tier low    ~anthropic/claude-haiku-latest   # pennies
/config set-tier medium ~anthropic/claude-sonnet-latest
/config set-tier high   ~anthropic/claude-opus-latest    # frontier
```

Zero-config still works: unset tiers fall back to the session model, so
tiers are a pure optimization, never a requirement.

The `/model` picker includes visible models discovered from your vendor CLIs,
not just Kolk's original model ladder. Claude family aliases remain alongside
separately selectable pinned versions; gateway previews are marked unverified
until a real turn confirms access. Codex choices follow its live catalog.
Use `/models --refresh` to refresh discovery, then `/model` to choose. Hidden
and retired vendor rows are not offered; signed-out choices explain how to log in.

## The local dashboard

Every model call is appended to `~/.local/share/kolk/stats.jsonl` — plain JSONL,
no database, no telemetry, nothing ever leaves your machine. Rate turns as
you go with `/rate 1-5`, then:

```
kolk-code> /stats
MODEL                            CALLS     TOKENS      COST     AVG  RATING  MODES
anthropic/claude-sonnet-4.6         42     181203     $1.24   2100ms    4.6★  code:42
google/gemini-2.5-flash             67      88410     $0.04    390ms    4.1★  chat:67
deepseek/deepseek-chat              12      31877     $0.01    720ms    3.5★  chat:12
TOTAL                              121     301490     $1.29
```

Per-turn cost/latency footers keep it visible in the moment; the dashboard
accumulates the judgment over time: which model is worth what, in *your*
hands, on *your* tasks. Costs are exact on OpenRouter (reported by the API),
token-based elsewhere.

## Install & setup

```bash
curl -fsSL https://kolkrabbi.francomichetti.com/install.sh | sh   # macOS and Linux, amd64 and arm64
kolk                                                              # starts a session when credentials are available
```

Then, in the session:

```
/key                    # asks for the key, hidden; any supported provider
```

Once the session is open, `/key` handles key storage without a config edit.

Known limitation up to 1.3.7: without an OpenRouter key, `kolk` exits before the
in-session `/key` is reachable. A saved key or an `OPENROUTER_API_KEY` environment
value, or a keyless compatible/local endpoint, is needed to open that first
session. The next release opens the session without a key.

Commands live **inside** the session: `kolk` opens one and `/key`, `/model`, `/config`,
`/stats` and the rest work there. `kolk sessions`, `kolk serve`, `kolk uninstall`,
`kolk update` and `kolk help` are also available outside a session.

The install script picks a writable directory on your `PATH` (override with
`KOLK_INSTALL_DIR`), pins a version with `KOLK_VERSION`, and verifies the download's
SHA-256 against the release's `checksums.txt` before it installs anything.

Three other ways in, if you prefer them:

```bash
brew install onembyte/tap/kolk                             # macOS and Linux
go install github.com/onembyte/kolkrabbi/cmd/kolk@latest   # Go 1.25+, two dependencies
git clone https://github.com/onembyte/kolkrabbi && cd kolkrabbi && go build -o kolk ./cmd/kolk
```

The Homebrew formula lives in [`onembyte/homebrew-tap`](https://github.com/onembyte/homebrew-tap)
and is generated by [`scripts/update-homebrew-tap.sh`](scripts/update-homebrew-tap.sh) from the
release's own signed `checksums.txt`, so `brew` verifies the same bytes the release signed. It is
regenerated per release by hand; nothing in CI holds a token for another repository.

The fully-qualified name above works as typed. Homebrew 6 will not resolve a *short* name from a
third-party tap until you trust it, so if you would rather type `brew install kolkrabbi` or
`brew install kolk`, trust the tap once first:

```bash
brew tap onembyte/tap && brew trust onembyte/tap   # then: brew install kolkrabbi
```

`kolkrabbi` is an alias for `kolk`, because the project and the binary have different names and
people will try both. Plain `brew install kolkrabbi`, with no tap at all, would need the formula in
homebrew-core, whose bar for a repository owner submitting their own project is 90 forks, 90
watchers or 225 stars, and an age over 30 days. Not yet.

`kolk update` outside a session or `/update` inside one replaces the running binary with the current release, verifying its
checksum first. Nothing checks for updates on its own — no background poll, no startup
nudge. kolk contacts the release server when you ask it to and not otherwise.

Every release ships four archives with a `checksums.txt` signed by keyless Cosign. If
you want signature-level assurance rather than checksum-level, `scripts/verify-release.sh
v1.2.3` verifies the signature against the release workflow's identity. One wrinkle worth
knowing: an archive downloaded from the Releases page **in a browser** is quarantined by
macOS and needs `xattr -d com.apple.quarantine kolk` before it will run. The install
script's downloads are not quarantined, so this only bites manual downloads.

### Start free automatically

For every new session without an explicit model, kolk asks OpenRouter's live catalog
for zero-cost, tool-capable models and prefers the strongest coding-oriented option.
If the catalog is unavailable, it uses OpenRouter's guaranteed zero-cost
`openrouter/free` router. A saved model, `--model`, or a genuinely custom effort-tier
map still wins because those are explicit user choices.

Earlier builds documented an all-tier `stealth/ox-alpha` preset as free. That model is
no longer guaranteed to cost zero, so kolk recognizes that exact old preset and uses
live free-model discovery instead. `/model` lists current models with context size
and $/1M pricing when you want to make a deliberate override.

## Usage

```bash
kolk                          # interactive, code mode
kolk --mode chat              # start in chat
kolk --mode agent "plan, implement, and verify this change"
kolk --permission auto-approve "run the tests and fix failures"   # edits flow, commands still ask
kolk -r                       # resume the most recent session
kolk -m ollama/qwen2.5-coder:7b # local session; no remote API key required
kolk --base-url http://localhost:11434/v1 -m qwen2.5-coder:14b "..."  # Ollama — keyless; the OpenRouter key never leaves openrouter.ai
```

Outside a session, these commands are available:

```bash
kolk sessions                      # this folder's saved conversations (--all for the machine)
kolk sessions search <text>        # …and search, rename, fork, export or rm one
kolk serve --addr 127.0.0.1:7777   # host a session for a client — it asks which one, or start a new one
kolk uninstall                     # remove kolk and everything it stored
kolk update                        # check for and install the latest release
kolk help                          # what kolk is, and every command in and out of a session
```

`kolk sessions` lists the conversations started in this folder or below it, because
that is the question you are asking when you run it; `--all` widens it back to the
machine. `kolk serve` asks which saved session to host before it binds anything —
`--session <id>` or `--new` answer it up front, and a piped stdin is never blocked.

Everything else is in-session: `/key`, `/model`, `/config`, `/stats`, `/dash`,
`/sandbox`, `/localia`, `/plans`, `/pmodels`, `/pmodels-refresh`, `/update`, `/doctor`, `/devices`, `/version`,
`/mode`, `/effort`, `/rate 1-5`, `/diff`, `/changes`,
`/undo`, `/rewind`, `/plan`, `/compact`, `/remember`, `/new`,
`/permissions [ask|auto-approve|full-auto]`, `/help` — `/help` lists all of
them. `/permissions` without an argument lists the three tiers and marks the
active one; `/ask`, `/auto-approve` and `/full-auto` switch straight to one.
`@` completes a file path against the project, and the status line carries
mode, model, effort, context use, and what the session has cost.
Append `/saga` to any request that needs careful, checkpointed progression; its
chapter activity and durable log appear in the running session. Each later
`/saga` request works the next chapter of the saga in `SAGA.md` — the goal stays,
your text rides along as a note — and once that saga is finished, the next
`/saga` archives it and starts a new one.
In the interactive TUI, ↑ reloads the last message; one Ctrl+C clears only the
composer, while a second consecutive Ctrl+C exits. Single-shot Ctrl+C still
aborts that run.

## Sessions, checkpoints, project memory

- **Sessions** auto-save at every step that matters (atomic writes) to
  `~/.local/share/kolk/sessions/`: the end of a turn, either side of a tool that
  changes your files, before a permission prompt, and on pause, `/undo` and
  `/compact`. Chat between those is coalesced and written at most every two
  seconds, so a long tool run costs a handful of writes rather than one per
  message. Resume with `-r`/`-s <id>`. `-r` resumes the work
  done in *this* directory, and says so when it reaches into another project.
  Interrupted tool calls are repaired on resume so the history stays API-valid.
  `kolk sessions search|rename|fork|export` covers the rest.
- **Context** is measured from provider-reported tokens and shown in the status
  line. A filling session compacts at a turn boundary and says what it gave up;
  `/compact` forces it, `/compact undo` puts the conversation back, and a turn
  refused for length is recovered rather than lost.
- **Checkpoints**: in a git repository every turn starts with a snapshot of the
  working tree, kept outside it, so what `bash` changed can be taken back too. A
  file git ignores is not in it. kolk copies such a file, and every file where
  there is no repository, before its own `write_file`/`edit_file`; what `bash`
  does to one stays, so a `.env` it deleted stays deleted. Without a repository
  the session says so when it starts. `/changes` lists what each turn changed,
  `/diff` shows what is left of it as diffs, without what you changed between
  turns, `/rewind` restores the files of the last turn that changed any, and
  `/undo` takes back the last turn, its files *and* its conversation (both are
  repeatable and survive restarts). What you
  change after a turn ends is left alone. From a file you changed too, git takes
  only the turn's part out; where the two touch, and in a file git ignores, it is
  kept as it is and named. `/undo all` puts back everything since the turn began.
- **Project memory**: `KOLKRABBI.md` or `AGENTS.md` in the working directory
  is added to the system prompt. `/remember` adds one line of personal guidance
  beneath it, without editing a project file.

## Sandbox testing (no network, no key, no cost)

`./scripts/test.sh` runs the complete suite fully offline, including an
end-to-end drive of the code loop against a scripted in-process mock of the OpenRouter API
(`internal/enginetest`) that streams realistically fragmented SSE with usage
chunks. For manual rehearsal:

```bash
go run ./cmd/kolk-mock       # prints its URL; scripted demo session inside
kolk --base-url <url> --permission full-auto "create the hello file"
```

## What the model can do

| Tool | Purpose | Confirmed? | Checkpointed? |
|---|---|---|---|
| `bash` | run a shell command (30s–900s, set by effort) | yes | in a git repository, except ignored files |
| `read_file` | read a file with line numbers | no | — |
| `write_file` | create/overwrite a file | yes | yes |
| `edit_file` | unique exact find/replace | yes | yes |
| `list_dir` | list a directory | no | — |
| `ask_user` | ask you a question and wait for the answer | no | — |

`/mcp add <name> <command>` adds the tools of an MCP server beside these, as
`<name>__<tool>`. Each call asks, unless a rule such as `allow mcp(<name>__*)`
covers it or the session is in `full-auto`.

Chat mode carries no tools at all. Code mode and agent subagents share the same
gates.

File paths are confined to the project — the enclosing git repository, or the
working directory when there is none. Reaching outside it asks first, and in
`full-auto` it proceeds but is logged with the path and the reason the model
gave for needing it.

Three permission tiers decide how much happens without a prompt:

| tier | inside the project | shell commands | outside the project |
|---|---|---|---|
| `ask` (default) | asks before writing | asks | asks |
| `auto-approve` | edits without asking | asks | asks |
| `full-auto` | edits without asking | runs | proceeds, and logs it |

**No tier removes the floor.** Credential files (`~/.ssh`, `~/.aws`, `~/.gnupg`,
`credentials.json`), writes into system directories, `sudo`, piping a download
into a shell, and unrecoverable deletes are refused in all three, `full-auto`
included. An agent that cannot refuse anything is not one you can leave
running.

## Architecture

```
cmd/kolk               flags, REPL, subcommands (config/models/sessions/stats…)
cmd/kolkd              headless daemon over the same event protocol
cmd/kolk-mock          standalone mock for manual sandbox runs
protocol/, spec/       the versioned event envelope and its golden frames
internal/provider      streaming SSE client, tool-call reassembly, usage/cost
internal/engine        chat/code/agent modes, effort tiers, orchestration, saga
internal/tools         tool schemas + execution, confirm gating, ckpt hook
internal/session       persistent conversations (atomic JSON), compaction
internal/mcp           tool servers over stdio, started when a turn needs them
internal/checkpoint    pre-change snapshots, per-turn rewind
internal/stats         local JSONL store + aggregation (the dashboard)
internal/dash          server-rendered, loopback-only usage dashboard
internal/bus, serve    event bus and the NDJSON / stdio / SSE surfaces
internal/devices       pairing codes and per-device tokens for remote access
internal/local         native Ollama setup, discovery, project lifetime, models and pulls; hardware fit
internal/tui, term     persistent composer, status line, terminal facts
internal/redact, secret, keystore   scrubbing and credential storage
internal/enginetest    scripted fake OpenRouter for offline e2e testing
```

Go module path: `github.com/onembyte/kolkrabbi`. Binary: `kolk`.

> This is the prototype layout. The hardened target architecture — one event bus
> with three byte-identical exits, a language-neutral `spec/` contract, and
> desktop/iPad/Android attaching as new directories — is
> [`docs/plan/02-architecture.md`](docs/plan/02-architecture.md); the open plan
> items are in [`PLAN.md`](PLAN.md).

## Roadmap and what kolk will not do

The roadmap is [`PLAN.md`](PLAN.md) and [`CHECKPOINTS.md`](CHECKPOINTS.md) — versioned with the code,
reviewed in a diff, and checked against each other by `make check`. Work goes in phases, not version
numbers: the ordering rule is *finish what is half-built before starting what is unbuilt, correctness
before the surface that displays it, and permissions before autonomy*.

Refusals are worth more than plans when you are deciding whether to use something, so the short list
of what kolk deliberately does **not** do:

- **No telemetry, no analytics, no background version check.** kolk contacts a server when you ask it
  to. `/update` checks for a release; nothing else phones anywhere.
- **No hosted service and no cloud sync.** Sessions are files on your disk.
- **No plugins compiled in Go**, and no dynamic loading into the agent's address space.
- **No native mobile apps.** A phone can steer a session over the local network instead.
- **No branch-per-session**, and no pull-request integration beyond GitHub's `gh`.
- **Windows is cross-built and advisory in CI, not supported.** macOS and Linux are.

The reasoning for each, and the condition that would change it, is in
[`docs/plan/23-roadmap-phasing-non-goals.md`](docs/plan/23-roadmap-phasing-non-goals.md).

## Known limitations / next steps

- Your ratings count where kolk chooses a model itself: in agent mode, three or
  more ratings of a model move it up or down. A chat or code turn stays on the
  model you picked; "send chat turns to my best-rated cheap model" is still ahead.
- `/undo` does not take back what a `bash` command did to files git ignores, to files
  in another repository inside your project, or to any file outside a git
  repository. Versions after 1.3.7 name the ignored files that were changed or
  deleted, except for what changed inside a folder git ignores, and give one that was
  only moved or renamed its old name back. A file that a command brought into the
  project, such as `mv ~/Downloads/logo.png .`, stays there and is named. Up to 1.3.7
  `/undo` deletes both, and that can be the only copy. Up to 1.3.7 an inner
  repository without a commit, such as after `git init` in a new folder, stops the
  snapshots; the session says so.
- `/undo` does not put back what kolk may not read, such as the files of a container
  that runs as another user. Versions after 1.3.7 name such a file when a turn changed
  or deleted it; what changed inside a folder that kolk may not look into is not named.
  Up to 1.3.7 one such file stops the snapshots, and when a command opens such a folder,
  `/undo` deletes what is in it.
- `/undo` leaves what kolk may read and not change, such as a folder that a container
  made as another user, names it, and puts back the rest. A folder of your own that is
  read only it opens for the moment. Up to 1.3.7 it stops at the first such file, with
  part of the files put back.
- Up to 1.3.7 `/undo` and `/rewind` also put back what you changed yourself after
  the turn, in a git repository, and keep no copy. Commit your own edits first.
  After a turn that changed no files, `/rewind` says there that there is nothing to
  rewind; the next `/rewind` is for the turn before it.
- Each subagent that writes gets a git worktree of its own; where git cannot do
  that, writers take turns in the one tree. Files git ignores and other repositories
  inside your project are not in a worktree and are not brought back from it; kolk
  names those a subagent made. When it moved a file there from somewhere else, such as a
  key to `.env`, and that was not brought back, the worktree stays and kolk says where.
  Take the file out, and then `git worktree remove --force <folder>` removes the rest. Up
  to 1.3.7 such a file and what a subagent committed there were lost, and all this held
  only for the vendors' own programs: other models' subagents all wrote in your tree, unless
  `/config set isolation shared` made them take turns. A dedicated critic is not
  built yet.
- Up to 1.3.7 a session expects a gateway key even when a subscription plan will
  answer the turns. After it only a one-line run (`kolk "..."`) does.
- Local models can be on this machine, on a box on the LAN, or at one exact
  address such as a Tailscale host: `/localia add rig 100.64.0.7:11434` probes
  it, says what runs there, and its models become `rig/<model>`. kolk tells an
  Ollama from anything OpenAI-compatible by asking, so Docker Model Runner and
  llama.cpp need no setting of their own, and it sends no key to any of them.
- Localia reuses an existing Ollama or installs the official native runtime through
  `/localia setup`, an approved pull, or local model selection. No Docker or sudo is needed.
  On Linux it adds the official ROCm or JetPack bundle an AMD GPU or Jetson needs, as Ollama's
  own installer does, and `/localia` and `/doctor` name any GPU it cannot serve.
  Project `local.ephemeral` defaults on: its runtime stops at session close and weights stay
  cached. Off retains a project runtime for later sessions. See [Localia](docs/localia.md)
  for platform scope, explicit model downloads and setup commands.
- MCP servers work over stdio (`/mcp add`); one you reach over HTTP or have to
  sign in to does not yet. There are no skills and no LSP.
- The execution sandbox is opt-in and off by default:
  `/sandbox on` (or `/config set sandbox on` to persist) confines kolk's own
  `bash` tool with Seatbelt on macOS and Landlock on Linux 5.13 or newer.
  Writes are limited to the project, its temp directory and the toolchain
  caches; credential paths such as `~/.ssh` stay unreadable even inside a
  widened root; `network = deny` is optional and is refused, not approximated,
  where the kernel cannot enforce it (Linux before 6.7). Off, commands keep
  their normal network access. Markdown slash commands and post-edit,
  post-write, and session-end hooks are available.
- A browser you pair with `kolk serve` can watch a session and send it turns. Its
  page has no button for a permission prompt yet; the server's API can answer one.
- Unix-only in practice (bash tool, ANSI colors); Windows is cross-built and
  advisory in CI, not supported.
