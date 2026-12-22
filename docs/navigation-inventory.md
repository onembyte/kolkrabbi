# Navigation inventory — replicating the model-picker UX across every command

Written by the Claude Code session for Codex's active leaf (2026-10-27). The owner's
addition to the active group says: extend model-style keyboard navigation to the other
slash commands — inventory each command's choices, typed inputs and confirmations —
and make the commands reachable by **pressing Enter on a blank composer**. This file
is that inventory and a proposed design for the second half. It changes no production
code; Codex owns the implementation, per AGENTS.md.

## Machinery already in place (group A)

`ModelPickEntry{ID, Name, Command, PickerTitle, Current, Draft, Efforts}` +
`tuiCommandPickerCommand` + the searchable filter (fuzzy over `ID` and `Name`) +
`Draft` fill-without-executing. Numeric immediate shortcuts work when
`PickerTitle == "effort"`. `/mode`, `/effort`, `/permissions`, `/sandbox`, `/theme`
are done. `/model` and `/config` had pickers before group A.

## The command palette: Enter on a blank composer

Today `KeyEnter` on an empty draft is a silent no-op (`editor.go` returns
`EditResult{}`). The owner wants it to open the commands.

- **Opens when**: `KeyEnter`, draft empty or whitespace, not busy, no overlay open
  (the same preconditions as `c.busy` queuing, checked in `HandleKey` *before*
  `editor.Update`). Busy keeps today's queue semantics — Enter mid-turn with an
  empty draft still does nothing, and with a draft still queues.
- **Rows**: one per `slashCommandTable` entry — `ID = "/"+name`, `Name = summary`,
  `PickerTitle = "command"`. The existing filter matches both fields, so summaries
  make commands findable by what they do ("rate", "sandbox", "standing guidance").
- **Enter on a row** follows one rule: **run only what a line-Enter would run
  anyway without further input, and only when it mutates nothing** —
  the immediate-run set is the no-argument status verbs: `/agents`, `/changes`,
  `/diff`, `/session`, `/stats`, `/version`, `/doctor`, `/help`, `/devices`.
  Everything else uses the existing `Draft` mechanism (fills `/name ` or
  `/name`), so the user's second Enter goes through the command's own argument,
  confirmation or hidden-input path. Destructive commands (`/undo`, `/rewind`,
  `/update`, `/new`, `/resume discard`, `/localia stop|rm|pull|direct`) are
  therefore unreachable from a single palette Enter by construction.
- **Never in the palette**: `saga` (an inline marker on a request, not a
  command). `/exit` and `/quit` appear but only Draft-fill.
- **Esc** cancels (existing `resolveModelPicker` dismissal path).

Test shape for the RED: empty+Enter opens a palette whose first row is a command
row; typed+Enter still submits the draft; busy+Enter still queues; selecting a
Draft row fills the composer and selects nothing to run; no destructive command is
in the immediate-run set.

## Per-command inventory

`bare` = behavior with no argument, as dispatched today. `picker` = proposed
treatment for the TUI. `palette` = Enter from the palette.

| command | arguments | bare today | input / confirm | proposed picker | palette |
|---|---|---|---|---|---|
| key | `[<provider>] \| - \| --why [<provider>] \| --backend <keychain\|file> [<provider>]` | hidden read of the key | typed, hidden input; never echo | keep typed path; choices already complete `--backend keychain\|file` | Draft-fill |
| mode | `[chat\|code\|agent]` | **picker (group A)** | — | done | run `/mode <choice>` |
| effort | `[low…ultra]` | **picker (group A)**, 1–5 shortcuts | — | done | run |
| model | `[id\|alias] [effort]` | **picker** | — | done | run `/model` (opens model picker) |
| models | `[--refresh] [filter]` | lists catalogs | typed filter | none (status) | Draft-fill |
| plans | `[filter] \| login <provider> <plan>` | lists plans | `login` is a typed flow (PTY/owned) | none for login | Draft-fill |
| plogin | `[filter]` | searches plans, starts login | typed | none | Draft-fill |
| pmodels | `[filter]` | lists plan models | typed | none | Draft-fill |
| pmodels-refresh | `[filter]` | refreshes, lists | typed | none | Draft-fill |
| agents | — | status of run | — | none | **run** |
| localia | `[setup\|stop\|models\|plan\|pull\|add\|rm\|list\|use\|direct]` | status view | `pull`/`direct` confirm or `--yes`; `stop`/`rm` destructive | bare `/localia` opens subcommand picker: `list`, `models`, `plan` fill their drafts, `setup` runs its flow, `stop`/`rm`/`pull`/`direct` Draft-fill (their confirms stay) | Draft-fill `/localia ` |
| compact | `[undo]` | shrinks now; `undo` restores | — | optional `{now, undo}` picker — **behavior change to bare, ask owner** | Draft-fill |
| remember | `[--project] <note>` | usage error without note | typed | none | Draft-fill |
| config | `[get\|set\|unset\|show]` | **picker (pre-A)** | typed values inside picker | done | run `/config` |
| update | — | replaces the binary after checksum | no confirm today | none — heavy | Draft-fill only |
| stats | `[--json]` | local dashboard text | — | none | **run** |
| dash | `[--addr …]` | opens browser | — | none | run |
| version | `[--json]` | prints build | — | none | **run** |
| rate | `<1-5>` | usage error | — | bare `/rate` opens 1–5 picker with numeric shortcuts, mirroring effort (safe: local stats only) | Draft-fill |
| permissions | `[ask\|auto-approve\|full-auto]` | **picker (group A)** | — | done | run |
| sandbox | `[on\|off]` | **picker (group A)** | — | done | run |
| ask / auto-approve / full-auto | — | set tier directly | — | none (already choices of /permissions) | run |
| new / clear | — | fresh saved session | — | none | Draft-fill |
| session | — | id, file, export | — | none | **run** |
| changes | — | lists session's files | — | none | **run** |
| diff | `[path]` | whole-session diff | — | none | **run** |
| plan | `[off]` | enters plan mode; `off` leaves | — | optional `{on, off}` picker — **behavior change to bare, ask owner** | Draft-fill |
| saga | inline marker | marks the request | — | **excluded** | excluded |
| devices | `[revoke <id>]` | lists paired devices | typed id | none (revoke is typed+confirmed) | **run** bare |
| undo | `[task <n> \| all]` | takes back last turn | destructive | none | Draft-fill only |
| rewind | `[all]` | restores files only | destructive | none | Draft-fill only |
| commit | — | drafts message from staged diff, stops | — | none | run |
| pr | — | drafts title/body, hands over `gh pr create` | — | none | run |
| doctor | — | checks keys/dirs/terminal/network | — | none | **run** |
| theme | `[kolkrabbi\|nord\|quiet]` | **picker (group A)** | — | done | run |
| mcp | `add <name> … \| rm <name> \| list \| tools` | `runMCP("")` lists | typed name/args | bare `/mcp` opens subcommand picker: `list`/`tools` run, `add`/`rm` Draft-fill | Draft-fill `/mcp ` |
| resume | `[discard]` | continues saved work | `discard` destructive | none | Draft-fill |
| continue | `[n]` | switches model, re-sends | heavy | none | Draft-fill |
| help | — | lists commands | — | none | **run** |
| exit / quit | — | quits | — | none | Draft-fill only |

## Proposed group order

Small groups, each independently verifiable, per the checkpoint contract:

- **Group B — `/rate`**: the smallest replication of the effort picker (fixed
  choices, numeric shortcuts, safe).
- **Group C — subcommand pickers**: `/localia` and `/mcp` (Draft-fill heavy;
  Codex's existing Draft test already sketches `/localia pull `).
- **Group D — the palette**: Enter on blank composer, per the design above. This
  is the owner's "navigate them when pressing enter on blank".
- **Owner questions** (do not change bare behavior without asking): bare
  `/compact` {now, undo} and bare `/plan` {on, off} pickers.

Guardrail from the active group's text: never silently execute destructive
operations — the palette's run-set and every Draft-fill path preserve each
command's own confirmation flow.