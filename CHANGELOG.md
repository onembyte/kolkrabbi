# Changelog

Notable changes to **kolkrabbi** (`kolk`). Generated from the commit history at each release tag;
`release:`, `chore:`, `docs:`, `test:` and `ci:` commits are omitted as noise.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and this project
follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Releases and prebuilt binaries: <https://github.com/onembyte/kolkrabbi/releases>

## [Unreleased]

### Security

- Releases are built with Go 1.26.12. 1.4.0 and earlier releases were built with
  Go 1.25.0, without the security fixes that Go has had since: its vulnerability
  database lists 45 that are in code kolk calls. By their descriptions most let a
  hostile server make kolk hang or use too much memory, and some are in how
  certificates and TLS connections are checked. A release is not published any more
  when the Go it is built with has a known vulnerability in code that kolk calls. If
  you build kolk from its source, use a current Go.

### Changed

- A message that has to wait for Ollama says so after a second: on the line that
  said "thinking", and above the answer in a plain session and a one-line run. It
  says whether Ollama is starting or loading the model, which can take minutes
  without a graphics card. Ollama tells the latter since 0.33.

### Fixed

- With about nine or more models in Ollama, kolk could not read their list: `/models`
  showed an error in its place, the menu did not know what each model can do, and
  `/localia add` said that there were none. This affected 1.2.20 to 1.4.0.
- A model with two names in Ollama, such as `llama3.2:latest` and `llama3.2:3b`, is
  listed under both, and no longer under one of them only.
- `/doctor` and `/localia` no longer ask Ollama about each model, one after the
  other, to count them or to list their names. That could take up to five seconds.
- When Ollama does not answer with its list of models, `/doctor`, `/localia`,
  `/localia add` and `/localia use` say so. They said that there were none, or
  nothing at all.
- `/models` and the menu of models list what Ollama has without asking about each
  model, from Ollama 0.34.1 on. An older one is asked about four at a time.
- On a slow connection the models of Ollama's cloud were never all listed: kolk asked
  about one after the other, stopped after five seconds, and began again from the
  first one the next time. It asks about four at a time and remembers each answer.

## [1.4.0] — 2026-12-27

Written by hand, from what was built and tested after 1.3.7.

### Security

- The key in `KOLK_API_KEY` goes only to the provider it belongs to: the one its
  format shows, or the one `KOLK_PROVIDER` names. 1.3.1 to 1.3.7 sent it to
  whichever provider the session used, so an OpenRouter key could reach Google or
  xAI, and an xAI, Google or Anthropic key, or a Claude subscription token, could
  reach OpenRouter. If you set that variable with a key of another provider than
  the one in use, replace that key. Keys saved with `/key` were not affected.
- A session on your own server, Ollama or an endpoint you attached, keeps its text
  there. With an OpenRouter key saved, 1.2.21 to 1.3.7 sent such a session's text
  to a model on OpenRouter to name the session, to summarise it when it grew long
  and to draft commits and pull requests.
- An address with a username or password in it is refused by `--base-url`,
  `/config` and `/localia add`, also when the password makes it read as something
  else. One that an earlier version saved is no longer shown by `/config` or
  `/doctor`, and the refusal says where it is set and how to remove it. If the `@`
  is a part of the path, write it as `%40`.
- `kolk serve --addr ""`, which is what a variable that is not set gives, is refused.
  Up to 1.3.7 it listened on every interface, on a port of its own choice and without a
  token. Another machine could read the event stream there. It could not send a prompt,
  answer a permission or list your sessions.

### Added

- `kolk` opens without a key. `/key` adds one and the same session goes on.
- Enter on an empty line opens a searchable list of the commands, and commands
  with choices open a menu. Choosing from the list only fills in the line.
- A session on a local model starts Ollama when it is not running, and shows what
  it prints in a panel beside the conversation, on a terminal of 80 columns or more;
  `/localia serve` opens and closes the panel, and starts an Ollama that is
  installed. It never installs one. The panel has what Ollama prints from its first
  line, also while it is still starting.
- `kolk update` works outside a session, and `/pmodels-refresh` asks signed-in
  providers for their models again.
- `mode` and `effort` can be saved with `/config set`, and a new session starts
  with them. They were listed before and never read.
- `kolk help` lists `KOLK_API_KEY` and `KOLK_PROVIDER`.

### Changed

- Model shortcuts mean a family's newest model: `sonnet`, `opus`, `haiku`,
  `gemini`, `flash`, `pro` and `deepseek` name what OpenRouter keeps up to date.
  They, `r1` and `coder` had meant models that are gone or cannot call tools. `o3`
  and `o3-mini` are no longer shortcuts.
- Words a command does not know stop it, and it says how it is used. `/undo tsk 2`
  took back the whole turn, `/full-auto off` turned full-auto on, and
  `/localia rm a b` removed `a` and said nothing of `b`.
- A Claude subscription session sends each new message instead of the whole
  conversation again, while the same Claude process is running.
- A long session opens faster: its largest event journal takes about 0.13 seconds
  to read instead of 1.2.

### Fixed

- `kolk sessions clear <id>` deleted every session, of every folder, in every
  release up to 1.3.7. It is refused now; `kolk sessions rm <id>` deletes one.
  `kolk sessions clear` alone still deletes them all.
- `/undo` and `/rewind` leave what you changed after the turn. In a git repository,
  1.2.2 to 1.3.7 put every file back to where the turn began, so your own later
  edits were lost, and listed as restored. From a file that you changed too, only
  what the turn did is taken out. Where both changed the same lines, or lines next
  to each other, the file is kept as it is and named. `/undo all` and `/rewind all` do what the
  plain commands did. A turn that kolk was killed in, or one from an earlier
  version, has no known end: `/undo` names the files and touches none.
- When the filter in the list of models or of settings finds nothing, the list says
  how to go on: Esc clears the filter, and Esc again closes the list.
- A repository inside your project that has no commit yet, such as after `git init` in
  a new folder, no longer stops the snapshots. Up to 1.3.7 `/undo` then covered only
  kolk's own edits for the rest of the session, and the turn that made the repository
  could not be taken back once another had begun. `/undo all` and `/rewind all` name such a folder as left; 1.3.7
  listed it as restored, and it was still there.
- In a linked git worktree, a submodule or a clone with its git folder elsewhere, a
  session no longer keeps a full copy of the project for `/undo`, and its first turn
  starts sooner. 1.2.2 to 1.3.7 made that copy in every session.
- `/undo` and `/rewind` name the files that git ignores, such as `.env`, when a
  command changed or deleted them: nothing has a copy of those, and up to 1.3.7 not a
  word was said. What changed inside a folder that git ignores is not named, unless the
  whole folder is gone.
- `/undo` and `/rewind` give a file that git ignores its old name back when a command
  moved, renamed or replaced it: after `mv .env .env.old`, or a renamed `node_modules`.
  1.2.2 to 1.3.7 deleted what the turn seemed to have made, and that was the only copy.
  When something else has the old name by then, the moved one stays and is named.
- `/undo` and `/rewind` leave a file that a command brought into the project from
  somewhere else, as `mv ~/Downloads/logo.png .` does, or `mv build/report.html .` out of
  a folder that git ignores, and name it. 1.2.2 to 1.3.7 deleted it, and there was no
  other copy. What was unpacked from an archive or copied with its old date stays as well.
- `kolk serve` on an address that other machines can reach says how to give it the
  token it needs: set `KOLK_AUTH_TOKEN`. 1.3.1 to 1.3.7 said to use `--token`, which they
  refuse. It says so before it asks which session to serve. With `--pair` on every
  interface, the address for the device is one that it can open, and no longer `[::]`.
- `kolk serve --addr unix:<path>` listens on a socket that only your own user can open,
  so it needs no token, and says what opens it. 1.3.7 asked for a token and printed an
  address that nothing can open. A second one on the same path is refused; it used to
  take the socket, and the first went on where nobody could reach it.
- `kolk serve --help` lists every option, `--session` and `--new` too, and is no
  error any more. A wrong option is answered in one line. An option without a value,
  such as `--pair`, takes none: `--pair=true` is refused before anything starts.
- `/undo all` and `/rewind all` no longer delete files that git ignores, such as
  `.env`, when `.gitignore` was changed or removed after the turn began. Up to 1.3.7
  a plain `/undo` or `/rewind` could do it too, when another message had followed.
- `/rewind` is for the last turn that changed files. In a git repository, up to 1.3.7,
  it said "nothing to rewind." after a question, and took back the edits when it was
  typed again. It also says when the conversation has turns after those edits.
- `/undo` and `/rewind` name only the files they put back. Outside a git repository,
  1.3.7 also listed those that you had put back yourself, and stopped at one that
  you had replaced by a link to the same text.
- `/undo` takes back one turn, the same one in the files and in the conversation. Up
  to 1.3.7 it could take back the files of the turn before as well: outside a git
  repository after a turn that had only answered a question, and anywhere after a
  `/rewind`, which itself says to use `/undo` next. `/undo all` after an `/undo` that
  left files puts those back and goes no further.
- An `/undo` after `/undo task <n>` takes the whole turn out of the conversation. Up
  to 1.3.7 the files of the turn went back, and all the conversation lost was the
  note about that subagent. What the model was told about a subagent of an earlier
  turn stays.
- `/undo` gives a file back its permission to be run, or takes it away again, when
  the turn changed that.
- git no longer tidies up behind a session because of what kolk asks it for. After the first
  snapshot of a project with thousands of files that are in no commit, or when a subagent got
  a tree of its own, it could go on packing in the background. A session that was deleted
  just then could stay in part. Your own commits still have git tidy up as you have set it.
- `/undo` and `/rewind` work after `git gc --prune=now`. kolk's snapshots borrow what your
  repository has already, and that command removes what no commit has, such as an edit that
  was staged and is not any more. 1.2.2 to 1.3.7 could then stop with an error, and the file
  that was to be put back could be gone from your folder. kolk keeps its own copy of those
  now. When a text is gone all the same, the file stays as it is and is named.
- A command that you stop with Esc can clean up after itself, for up to a second. Before, it was
  killed at once, and a `git add` or `git commit` left its lock in your repository: git then
  refused to work there until you deleted `.git/index.lock`.
- When you stop a turn that has just begun, the snapshots go on. Up to 1.3.7 the session had none
  from then on, and said nothing. Such a session has them again when you open it with this
  version.
- When kolk cannot take a snapshot of your project any more, because the disk is full for one, it
  says so in that turn, and why. Up to 1.3.7 it said nothing, and `/undo` then left what a
  command had changed as it was. `/undo` still takes back the turns before that one, which
  1.3.7 refused, and `/changes` lists them.
- Outside a git repository, and after the snapshots stopped, kolk does not know what a command
  changed. `/undo`, `/rewind`, `/changes` and `/diff` say so now for a turn in which one ran. Up to
  1.3.7 `/undo` said "no file changes" there.
- After the snapshots stopped, `/undo` brings back what a subagent wrote over. Up to 1.3.7 there was
  no copy of those files, so an edit of yours that was in no commit was gone.
- `/undo` brings back a file that is in git although an ignore rule covers it, when a subagent
  changed it. Up to 1.3.7 it was left as the subagent had made it.
- `/undo` and `/rewind` put back files with very long names, of some 230 bytes and more. Outside
  a git repository, 1.3.1 to 1.3.7 stopped with "file name too long".
- `/undo` and `/rewind` read what they are going to put back before they touch a file. When a
  disk had damaged it, 1.2.2 to 1.3.7 removed the file first and then stopped with an error.
  Now that file stays as it is and is named, and the others are put back. If a command had
  moved or copied it, and that is the only good copy, the copy stays too.
- `/undo` and `/rewind` take back kolk's own edit of a file git ignores, such as
  `.env`. In a git repository, 1.2.2 to 1.3.7 kept no copy of one: `/undo` said "no
  file changes" and the earlier content was lost. What a `bash` command does to
  such a file still cannot be taken back.
- `/changes` and `/diff` answer in a git repository. 1.2.2 to 1.3.7 said "no file
  changes recorded this session" there, whatever had changed. They now show what
  `bash` changed as well, deleted files, and why a binary or very large file is not
  shown. What you changed between turns is not in them; a file that both changed is
  shown as it is now, and `/diff` says that you or another program changed it too.
- When an Ollama that kolk started crashes, the next message starts another, and what
  the crashed one left running is ended. Up to 1.3.7 a session could be without its
  local model after that until kolk was started again. An Ollama that kolk stops has a
  second to clean up before it is killed.
- When Ollama cannot start, a full disk for one, kolk says so at once and gives Ollama's
  own reason. Up to 1.3.7 it waited 15 seconds, and then said only that Ollama had
  never answered.
- A provider's sign-in that is stopped with Ctrl-C, or that crashes, leaves the terminal
  as it was. Up to 1.3.7, in a session without the full-screen interface
  (`TERM=dumb`), what you typed after that could stay invisible, or the session did
  not react to it. The sign-in also has a second to clean up now before it is killed.
- Where kolk cannot make a terminal for a provider's sign-in, as in a container without
  `/dev/pts`, it says how to sign in all the same: from a session without the
  full-screen interface (`TERM=dumb`). Up to 1.3.7 it showed only the system's error.
- A subagent on an OpenRouter or local model works in the git worktree it is given.
  In 1.3.1 to 1.3.7 its files and commands went to your own tree instead, at the
  same time as the other subagents', and `/undo task <n>` said that it had changed
  no files. With `--permission auto-approve` it could not write at all. It starts in
  the folder you started kolk in, and your permission rules hold for it by the names
  files have in your project.
- What a subagent did in its own worktree is brought over, or kolk says what was
  not. In 1.3.1 to 1.3.7 everything a Claude, Codex or Copilot subagent had
  committed there was lost, and it was reported as completed. All its work was lost
  when it had made a repository in a folder, as `git init` does. Committed work
  arrives as changes you have not committed. A repository it made stays in its worktree, and kolk says where. Files
  git ignores, such as `.env`, are still not brought over; they are named now.
- What a subagent wrote in a folder that it had closed (`chmod 000`) arrives. 1.3.1 to
  1.3.7 dropped it without a word, and deleted the files that your project had in that
  folder. One that kolk may not open, as a container can leave it, is named, and the
  worktree stays.
- A worktree with a read-only folder in it, such as a Go module cache, is removed when the
  subagent is done. It stayed on your disk.
- A file that a subagent moved into its worktree from somewhere else is not lost. What
  is brought over keeps its date, and `/undo` leaves it in your project, as it leaves one
  that a command moved there. What git ignores, such as a key moved to `.env`, is not
  brought over: the worktree stays for it, and kolk says where, also when you stop the
  run. In 1.3.1 to 1.3.7 such a file went with the worktree of a Claude, Codex or Copilot
  subagent.
- `/undo` and `/rewind` give a file back byte for byte. In a project whose
  `.gitattributes` have git convert files, such as `* text=auto`, a file with CRLF
  line endings came back with LF, a notebook that git keeps without its output came
  back without it, and a command that changed only line endings was not seen. Where
  a filter could not run, for example without `git-lfs`, there were no snapshots at
  all. When only the line endings of a file changed, `/diff` says that. A session that
  an earlier version began keeps the old behaviour until it ends.
- A subagent in its own worktree has your files byte for byte, and its work arrives
  that way. Where git converts files, 1.3.1 to 1.3.7 gave a Claude, Codex or Copilot
  subagent what git made of them: a file with CRLF line endings that it edited came
  back with LF, a notebook that git keeps without its output lost it, and a change of
  line endings alone was dropped, with the task called completed. One that wrote
  `*.txt text` into `.gitattributes` changed the line endings of all your `.txt` files.
- What you have git ignore outside of `.gitignore`, in `.git/info/exclude` or in a file
  that `core.excludesFile` names for the repository, is in no snapshot, like the rest
  that git ignores. 1.2.2 to 1.3.7 copied such files into the session's folder, and
  `/undo` deleted what a command had written there. When a command changes one,
  `/undo` names it and does not put it back.
- `/undo`, `/changes` and `/diff` work when git has a warning before each answer. It has one
  for the old setting `core.fsyncObjectFiles`, for example. With it, 1.2.2 to 1.3.7 said "no
  file changes" and could undo nothing in a repository.
- A saga does not begin a chapter that it could not take back, and says why. With a conflict
  that is not resolved it began, up to 1.3.7. When the chapter failed, your own uncommitted
  edits went with it. When it passed, they were in its commit, conflict markers too.
- A saga works in a new repository that has no commit yet. Your own files stay out of the
  chapter's commit, and a chapter that fails is taken back. A file that you announced with
  `git add -N` is no trouble any more either.
- When git refuses something in a saga, such as a commit that a hook stops, you read what was
  said. Up to 1.3.7 that was only "exit status 1".
- A limit no longer ends a saga. When a chapter's model paused at one, that was a strike, and
  so was each `/saga` until the limit lifted, although no model was asked: at three the saga
  was blocked. The same happened after a model had failed, when the next `/saga` had a note.
  With the same words the model went on in the middle, and what it had written before was not
  in the commit. Now the next attempt begins anew, and `/saga` waits while something else does.
- A saga checks a chapter whose model commits by itself. Up to 1.3.7 there was nothing left to
  commit then, so your project's checks did not run and the chapter passed. When the checks
  fail, those commits are taken back with the rest: you are on the branch you were on, where
  it was. kolk names the commits, and git keeps them for some weeks.
- When a chapter that has made commits by itself is stopped, those commits are no longer
  taken for checked work. The next attempt takes them back with the rest, and names them. One
  that goes on after a limit has them checked with the rest. If you commit on top of them, push
  them or change to a new branch, they stay.
- What you had changed or staged, and what git ignores, no longer ends up in a commit that a
  chapter's model makes by itself, with `git add -A` for example. Up to 1.3.7 your `.env` could
  be in one, and nothing said so. The chapter's work is committed again without your files, and
  kolk names those and the old commits, which git keeps for some weeks. Commits that are pushed
  already, or on another branch, stay as they are, and kolk says which files of yours they have.
- Your last commit stays on the branch when a chapter goes back to an older one, with
  `git reset HEAD~1` for example. Up to 1.3.7 the chapter passed, your commit was gone from the
  branch, with `--hard` its files too, and nothing said so. When a chapter has replaced commits,
  with an amend for one, or leaves you on another branch, that stays, and kolk says so.
- A new file that you had staged stays out of a chapter's commit when the chapter has unstaged
  everything, with a plain `git reset`, and is staged afterwards as it was.
- When a chapter passes that has thrown away edits of yours that were in no commit, with
  `git checkout .`, `git stash` or `git reset --hard`, kolk says which files they were in, with
  the command that brings them back. Up to 1.3.7 they were gone without a word. Of a file that
  you had staged in part, the staged half was in the chapter's commit; it stays out now.
- kolk also says so when the chapter has written in such a file afterwards. Your lines are gone
  then beside new ones of the chapter's, so you read a command that shows what is different and
  changes nothing. Where the chapter has written in the place of your change, or right beside it,
  kolk cannot tell, and says nothing of that change.
- A saga keeps a goal of several lines. From its second chapter on, only the first line was left.
- What a failed check said can no longer change a saga. It stands in `SAGA.md`, and a line in it
  such as `## Failures` made kolk forget the chapters after it; `- **Status**: done` made a failed
  chapter count as done.
- What you write into `SAGA.md` yourself stays there: a note, a list below a criterion, a section
  of your own. kolk deleted it the next time it wrote the file.
- That is so while a chapter is at work, too. kolk used to write the file from what it had read
  before. The goal and the limits still count only when you change them between two chapters,
  and kolk says so.
- You can add a chapter to a saga in progress. A line `### Chapter 4: a login form` in `SAGA.md`
  is enough, and what you write below it is for the model. Without a status line such a chapter
  was never worked on.
- A chapter whose status in `SAGA.md` is a word that kolk does not know, such as `todo`, was
  passed over without a word, and the saga could be called complete. kolk now says which chapter
  it is and what to write, before a model is asked. `Pending` and `done` are understood.
- The same holds for the status of the saga itself. With `paused` there kolk worked on it, and
  after `Done` a new request was still taken for a note to the old saga.
- When the last chapter that a saga's limit allows fails, it is tried again like any other. And
  when you write the chapters yourself, kolk works on as many as the limit allows; with 15 or
  more in `SAGA.md` it had worked on none.
- When a saga stops at its chapter or cost limit, kolk says where to raise it.
- The next attempt at a chapter is told why the last one failed, also when you have started kolk
  anew in between. Of what a check says, the model and `SAGA.md` get at most 12,000 bytes, from
  its beginning and its end.
- A chapter that has deleted `SAGA.md`, with `git clean` for example, can be committed. kolk
  writes the file again first.
- A saga that takes back a failed chapter also puts back your new files that git does not have
  yet, when the chapter has deleted or changed them. Up to 1.3.7 those were lost, after
  `git clean -fd` for one. When the chapter passes, kolk names them, with the command that
  brings your text back. It keeps a copy of files up to 10 MB, and of 100 MB in all.
  It names the others when a chapter deletes them, or when they are written to in the meantime.
- The same goes for a chapter that was stopped or whose model failed. kolk names those files at
  once, and the next attempt puts them back first, but for what you have changed since. A chapter
  that goes on after a limit, and then fails, is taken back with what it had done to them before.
- A chapter that works only on such files has its checks run. Up to 1.3.7 it passed without them.
- When a chapter fails that has moved a file of yours, the moved file is not deleted when it may
  be the only copy: your `.env` under another name, a picture from another folder, a large file
  or a repository inside the project. Up to 1.3.7 all of these were gone, and nothing said so.
  Now they stay where the chapter has put them, and kolk names them. When one was put over a
  file of the project, that file is back, and you read how to get the other one.
- A saga leaves out of its commits what git ignored when the chapter began, your `.env` for
  one, and names it. Up to 1.3.7 a chapter that took a rule out of `.gitignore` had such files
  in its commit. When it had staged everything and then failed, they were deleted.
- The same goes for such a file under another name. Up to 1.3.7 a chapter that moved `.env` to
  `config/env`, or copied it, had the text in its commit, and nothing said so. Now the file
  stays where it is and out of the commit, also out of one that the chapter's model makes by
  itself, and kolk says which it is and where it is from. When you do want it in git, commit it
  yourself. What chapters of the saga have built, in a `dist` that git ignores for one, can be
  copied and committed as before. A copy that the chapter has changed as well is not recognised.
- A repository of your own inside the project, which git was not told of, stays out of a
  saga's commit when the chapter stages everything.
- `/resume` goes on with a chapter of a saga inside the saga, and so does kolk by itself when
  the limit lifts. Up to 1.3.7 the model finished it like any other request: nothing checked
  the work or committed it, and the saga did not know of it. What you change while a chapter
  waits stays yours and is not taken back with it. The chapter's commit has it only when the
  chapter goes on to change the same file.
- A chapter that fails leaves a folder that you have made in the place of a file. When that
  was not staged yet, 1.3.7 deleted the folder and all that was in it.
- A saga asks git for your name and address before it asks a model for anything. Without
  them a chapter was done and paid for, its commit failed, and it counted as a strike.
- A saga works in a sparse checkout. When a chapter wrote files outside of what is checked
  out, its commit failed, or had only the rest and nothing was said.
- A saga's commit no longer has a repository inside your project, such as a submodule, that
  you had moved to another commit. When a chapter that fails had moved or removed one, it
  stays as it is, and you read which one. Up to 1.3.7 nothing was said.
- A saga can commit a chapter that put a link in the place of a folder while you had changes
  of your own.
- A saga can take a chapter back after git has cleaned up. What kolk notes down of your files
  is in no commit, so git removed it after some weeks, and at once when a chapter ran
  `git gc --prune=now`. Up to 1.3.7 an edit of yours that such a chapter had written over was
  gone. git is told to keep it now, for as long as the chapter needs it. None of it is in
  `git log --all`, or in a push of everything.
- A saga leaves alone what you did after a chapter was stopped. When you went on with it,
  1.3.1 to 1.3.7 deleted the files you had made since and undid your edits. Now only what
  the chapter did is taken back. A file that you both changed stays, and is named.
- When the model fails in the middle of a chapter, the next attempt begins where the chapter
  began. It committed only its own half before, and the other stayed in your files without
  a word.
- When a chapter of a saga fails, what it did in a read-only folder is taken back too.
  Up to 1.3.7 that stopped at the first such file, and what the chapter had made stayed in
  your project without a word. Files that kolk may not change are named.
- `/undo` and `/rewind` no longer stop half-way at a file that kolk may not change, such as
  one in a folder that a container made as another user, or another user's file in a folder
  that is shared as `/tmp` is. They leave it, name it, and put back the rest. A folder of your
  own that is read only is opened for the moment.
- A saga no longer deletes new files of yours when a chapter fails that had run
  `git add -A`. 1.3.1 to 1.3.7 took them for the chapter's, and nothing else had a copy.
- A saga's commit has only what its chapter changed. Files you had staged were committed with
  it. They stay staged now, and a chapter that is taken back leaves what is staged as it was.
- A saga does not start, commit or take anything back while a merge, a cherry-pick or a
  revert of yours is under way, because its commit would have ended that. The same goes for
  a rebase, a `git am` and a bisect: when you stop one of those, a chapter's commit is gone.
- A saga works with files of any name. With a name that has an accent, a quote or a line
  break in it, such as `clé.txt`, 1.3.1 to 1.3.7 could not commit a chapter while you had
  changes of your own, and a chapter that failed left the file. A name that is a pattern, such
  as `[ID].tsx`, could take a file of yours into the chapter's commit.
- A saga can go on after a chapter began with more than about 64 KB of names of files that
  are not in git. `SAGA.md` could not be read back.
- A saga commits a chapter that moved or removed a file with git while you had changes of
  your own, and one that made thousands of files.
- A saga takes back only what its chapter did when the project has very many files. With
  more than a megabyte of names, 1.3.1 to 1.3.7 could delete files that you had not added
  to git. A saga also works with a git that warns.
- `/commit` and the note about your uncommitted files no longer take a warning of git's for
  a change.
- `/undo` no longer deletes what is in a folder that kolk could not look into when the turn
  began, such as the data folder of a container, and that a command then opened. 1.2.2 to
  1.3.7 did, and it could be the only copy.
- A file that kolk may not read no longer leaves the session without snapshots, and a
  folder of that kind no longer makes `/undo` fail. Everything else is put back. When
  a turn changed, deleted or made such a file, `/undo` names it.
- `/undo all` leaves an empty folder where it is.
- Your git settings no longer change what a subagent's work becomes in your files.
  With `diff.noprefix` set, 1.3.1 to 1.3.7 could make a change to `sub/a.txt` in
  the `a.txt` above it, or a new file one folder too high, and call the task
  completed. With a `textconv` for a kind of file, its converted text took the
  file's place.
- `/undo` works when you sign your commits. Up to 1.3.7 kolk asked for a signature
  at each turn, and when there was none, `/undo` could say "no file changes" after
  a command had changed some. A git hook that you have for every repository did the
  same. kolk's own snapshots and worktrees are not signed and run no hook now, also
  not `post-checkout`. The commits you ask for are signed, and run your hooks, as
  before.
- In a sparse checkout, each subagent gets a worktree of its own, as everywhere
  else. 1.3.1 to 1.3.7 had them take turns in your tree. A change to a file that you
  do not have checked out is not brought over; kolk names the file and keeps the
  work in a patch.
- kolk can be asked something from a git hook. Up to 1.3.7, one in `pre-commit` had
  every file staged, also those you never added, and made the commit fail; in
  `prepare-commit-msg` they stayed staged, and kolk was told that they were part
  of the commit. From a hook in a git worktree, subagents could leave a commit of
  kolk's own on your branch, with your untracked files in it. The same went for
  `GIT_DIR` set in your shell.
- A subagent's worktree has the files that git tracks although `.gitignore` covers
  them. They were missing from it.
- `/undo task <n>` no longer deletes files that were there before the subagent. When
  one took a rule out of `.gitignore`, 1.2.16 to 1.3.7 removed what the rule had
  covered, such as `.env`, and listed it as restored. A file called `[ID].tsx` could
  put back `I.tsx` as well, over your own changes, and one whose name begins with a
  colon was not put back at all. A repository the subagent made, or a file it had
  turned into a folder, stopped the undo half-way. It names every file it leaves
  alone now, with the reason.
- `/undo task <n>` takes back files with an accent, a quote or another special
  character in their name, and a file the subagent moved. 1.2.16 to 1.3.7 said it
  had, and had not. `/undo` left such a file readable by everyone when it had been
  private, and showed its name in code.
- An `/undo` that was refused, because a link was in the way, can be run again as
  its message says. The copies of the files it had already restored were gone.
- A free session no longer moves to `openrouter/auto`, which is billed, when the
  free models are rate-limited. 1.1.7 to 1.3.7 could.
- A Claude Max sign-in stays Claude Max after an answer from Haiku or Sonnet. It
  was recorded as Claude Pro, and Opus was refused from then on.
- On a Claude subscription, a question gets its own answer. When a command Claude
  had left running ended between two questions, 1.2.0 to 1.3.7 showed what Claude
  said about that as the answer to the next question, and every later answer was
  one behind. It is shown separately now, before the answer.
- One answered turn no longer hides a provider's other models, and looking a
  provider's models up keeps what was learned while it ran.
- A Codex or Copilot turn ends when the program has answered. If it left something
  running, such as a server, 1.2.21 to 1.3.7 waited for that, and cancelling did
  not end it. A cancelled turn also stops what the program started in the
  background.
- A Claude process or an MCP server that crashed is reported at once, and quitting
  no longer takes six seconds when something Claude started is still running. A
  cancelled MCP server gets the time to end that it was meant to have.
- A model on a server you added with `/localia add` answers without an OpenRouter
  key, also in a one-line run. 1.3.4 to 1.3.7 asked for one first.
- `/doctor` checks the address the session uses, and lists the keys kolk would use,
  those in the keychain and those of Google and xAI included.
- The advice for a key that cannot be read works, and messages name commands that
  exist.
- `auto_restart_after_update` can be unset.
- A limit you write in `SAGA.md` without spaces, such as `$1/$50`, is read. Up to
  1.3.7 kolk kept its own $5, and its own number of chapters and strikes.

## [1.3.7] — 2026-10-07

### Fixed

- Bare `/effort` opens a keyboard-selectable TUI picker at the current level.
- Model choices include distinct discovered Claude versions and visible Codex
  models, preserving native dispatch, preview status and account-bound routes.
- `/models --refresh` reaches catalog discovery and appears in help/completion;
  outside-session help and retired-command guidance point to `/models`.

Credential-free startup remains an open onboarding task; this release does not
change that requirement or model entitlement.

The releases from 1.2.2 to 1.3.6 have no entry here; their commits are listed on
the releases page.

## [1.2.1] — 2026-08-27

### Added

- The octopus at icon size, and a frame with nothing in the way
- A session overview that can be polled
- A running session holds a lock, so liveness can be observed
- Show every provider, and dim the ones with no adapter

### Fixed

- The mock stopped offering a flag that was removed

## [1.2.0] — 2026-08-26

### Added

- A device token means less than the operator's
- Say how a served port can be reached, and by whom
- Pair a device with a short-lived code
- One revocable token per paired device
- /plan is read-only mode built from permission rules
- /diff shows what the session changed
- /undo takes back a turn's files and its conversation together
- Show context and session cost in the status line
- Complete @file mentions against the project
- Show the actual change before approving an edit
- Run independent orchestrated tasks concurrently
- Show what an orchestrated run costs, and let it be capped
- Route each task to a named model slot
- A run reports its failures instead of vanishing
- Give orchestrated tasks a kind and real dependencies
- Make "always" mean a rule the user can read
- Permission rules with scopes
- Describe binaries and page through large files
- Never ask a question a subagent cannot answer
- Scrub every tool result, and catch secrets with no vendor
- Confine tools to the project and replace yolo with three tiers
- Give a session a name worth reading
- Serve the local dashboard
- Keep the conversation a compaction replaced
- Give standing notes a place that is not a project file
- Resume the work done in this directory
- Search, rename, fork and export sessions
- Recover a turn refused for being too long
- Compact a filling session at the turn boundary
- Shrink a conversation without breaking it
- Measure how full a model's context window is
- Install a managed runtime only when its bytes are pinned
- Ask before pulling a local model
- Plan a local model before anything is downloaded
- Configure the managed local runtime through kolk config
- Report what this machine could run locally
- Measure free space and NVIDIA VRAM for the fit planner
- Read the hardware snapshot from platform metadata
- Plan whether a local model actually fits
- Keep a session's effort inside what its plan offers
- Confirm a subscription connector when it first answers
- Record cache tokens wherever a provider reports them
- Move the provider with the model on a live switch
- Let an enabled connector choose the session's provider
- Add managed sidecar process starter
- Define managed local runtime spec

### Fixed

- Refuse to serve a wildcard address without a token
- Elide the middle of a long path, not its filename
- Assert the resolved path on every platform, not just Linux
- Make the orchestrator slot reach the orchestrator
- Send engine warnings through the writer that owns the screen
- Stop tool output truncation from splitting runes
- Stop the test suite writing into real Kolkrabbi state
- Keep new commands from taking the keyboard or the turn
- One effort level is one row, and list recent sessions
- Let one bad line cost one line, not a history
- Stop claiming a login Kolkrabbi never saw
- Charge a Claude session turn for its own usage only
- Anchor the saga artifact to the project it belongs to
- Recover the provider stream after an interrupted turn
- Scope the persistent provider process to the session
- Keep provider logins out of the owned terminal

## [1.1.14] — 2026-08-26

### Fixed

- Match loading octopus pixel icon

## [1.1.13] — 2026-08-26

### Fixed

- Shrink loading octopus icon

## [1.1.12] — 2026-08-26

### Fixed

- Satisfy error string lint
- Keep fallback free catalog rankable

## [1.1.11] — 2026-08-26

### Added

- Enforce free model ranking contract
- Add backend lifecycle ownership
- Reuse Claude session in backend
- Add persistent Claude session

### Fixed

- Close backend with CLI session

## [1.1.10] — 2026-08-26

### Added

- Add persistent line process
- Retain Claude tool event metadata
- Implement Claude chat backend
- Add engine chat backend seam
- Adapt Claude results to provider shape
- Stream Claude provider events
- Translate Claude stream frames
- Define Claude CLI invocation
- Add live plan login picker
- Add provider plan login handoff
- Add provider login handoff
- Show plan model auth status
- Add plan model catalog
- Show connector status in plans
- Persist provider connector metadata
- Add provider plan search

## [1.1.9] — 2026-08-26

### Added

- Filter models while typing

## [1.1.8] — 2026-08-26

### Fixed

- Include embedded dashboard entrypoint

## [1.1.7] — 2026-08-26

### Added

- Filter model catalog from slash command
- Advance saga command and guardrails

## [1.1.5] — 2026-08-24

### Added

- Add persistent purple composer
- Render markdown and diffs

## [1.1.4] — 2026-08-24

### Added

- Add durable credential scanner

### Fixed

- Bound detached output capture

## [1.1.3] — 2026-08-24

### Fixed

- Default to verified free coding models

## [1.1.2] — 2026-08-24

### Added

- Ship persistent interactive runtime
- Separate persistent screen regions

## [1.1.1] — 2026-08-24

### Added

- Add bounded event journal

### Fixed

- Prevent octopus frame flooding

## [1.1.0] — 2026-08-23

### Added

- Detect installed versions
- Narrate self-update progress
- Animate provider activity
- Expose provider activity lifecycle
- Add verified update commands
- Replace executable atomically
- Verify release artifacts
- Define release discovery
- List models in session
- Prefix prompts with kolk
- Add explicit auto approve command
- Define permission decisions
- Add copyable install command

### Fixed

- Retry temporary rate limits
- Recover empty completions
- Clarify first-run sequence

### Changed

- Close owner-stable transport contract

## [0.1.0] — 2026-08-23

### Added

- Define permission requests
- Define tool outcomes
- Define tool output
- Define tool starts
- Define tool requests
- Define completed messages
- Add capabilities catalog
- Define turn lifecycle
- Define session lifecycle
- Restore public agent mode
- Define hello handshake
- Add streamed delta contracts
- Add versioned envelope contract
- Verify published artifacts
- Add verified macos and linux installer
- Limit v0.1 to chat and code
- Complete first-run credential flow
- Add secure key onboarding and landing site
- A key type that cannot be printed, and one that stopped leaking
- Durable replace for every file that must not tear
- One owner for process execution, with group teardown
- XDG directories, and a one-time move off the prototype layout
- Guard rails — layer table, budgets, buildinfo, kolk version

### Fixed

- Show the Apache-2.0 license
- Wrap both errors on a failed move; add lint to make check

### Changed

- Rule on L5-to-L2, approve the migration ratchet, mark step 4 done
- Mark migration step 3 done (build session, dfafa41)
- Split main.go into internal/cli, table-driven
- Harden item 5 -- auth, keys and secrets
- Add the zero-config north star, binding on every item
- Harden item 4 -- subscription backends (Claude Max via the vendor CLI)
- Harden item 3 -- the provider layer
- Adopt github.com/onembyte/kolkrabbi module path and target package names
