# Agent rules

## Language

Answer in **English**. If the user asks in Ukrainian, answer in **Ukrainian**. Those
two are the only languages for replies: never answer in Chinese, whatever the
question's language.

Files in this repository come in English and Ukrainian pairs (`README.md` and
`README.uk.md`, `Lecture.md` and `Lecture.uk.md`, and so on). When editing one of a
pair, keep both in step.

## One worktree per task

Several agents can work on this repository at the same time. Never edit in the main
checkout (`/projects/agent-platform-course` or wherever `main` is checked out): it is
shared, and another agent's uncommitted work may be in it.

Start every task that changes files with its own branch and worktree, in `.worktrees/` of
the main checkout (ignored by Git). Not in `/tmp`: worktrees there were lost when the
sandbox restarted.

```sh
cd "$(git worktree list --porcelain | sed -n '1s/^worktree //p')"   # the main checkout
git fetch origin
git worktree add .worktrees/<slug> -b <type>/<slug>-<YYYY-MM-DD> origin/main
```

- `<type>` is `feat`, `fix`, `docs`, `chore` or `ci`, as in the existing branches.
- Work only inside your own worktree. When you search from the main checkout, leave out
  `.worktrees/` (`grep --exclude-dir=.worktrees`; `git grep` and `rg` skip it already):
  it holds other agents' copies of the same files.
- One branch belongs to one agent. Do not commit to, rebase or force-push another
  agent's branch.
- Changes you did not make are someone else's. Do not revert, stash, reformat or commit
  them; tell the user about them.
- Before you open a pull request, merge `origin/main` into your branch and run the
  checks again. In a conflict keep both sides' intent; ask the user when they contradict.
- After the merge, remove only your own worktree: `git worktree remove <path>`. If Git
  refuses because of uncommitted files, look at them; do not use `--force`.

`.env` is not in Git, so a new worktree has none. When a command needs it, link the
main checkout's file and do not commit or print it:
`ln -s <main checkout>/course/platform/.env course/platform/.env`.

**The cluster is shared, too.** `task push` (and `task up`) replaces the Platform in the
cluster with your whole worktree, so it undoes what another agent deployed from theirs.
Run it only when the user asked for a deployment, after merging `origin/main`, and one
agent at a time. If another worktree has Platform changes in progress, ask first.

## Changelog

Every change that a reader or user of the repository would notice gets a changelog
entry, in the same commit or pull request. Entries are separate files, so two agents
never edit the same one:

`changelog.d/<YYYY-MM-DD>-<slug>.md`, with the slug of your branch.

```markdown
# <What changed, in one line>

- **Area:** Platform | Day 1-4 | Skills | CI | Docs
- **Changed:** what is different now, and why.
- **Action needed:** what someone with a running Platform must do, or "none".
- **Checked:** what was tested, and what was not.
```

- Write only your own file. Update it while the branch is open; after the merge a
  further change gets a new file.
- Do not add a shared `CHANGELOG.md`: every branch would edit the same lines. To read
  the log, newest first: `ls -r changelog.d`.
- Entries are in English only; the pair rule above does not apply to them.
- Never put secrets, tokens or personal data in an entry.
