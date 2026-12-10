# Commit Judge — Design

The commit judge reviews every `git push` an AI agent makes against the skills
that cover the pushed files, before the push runs. It is off by default and is
turned on with `angry-bear judge enable`.

angry-bear's enforcement hook proves that the agent *loaded* the right skill
before it edited a file. The judge closes the loop: it checks that the pushed
change actually *follows* those skills.

## Goals

- **Free for anyone with Claude Code.** The defaults work with the `claude` CLI
  on the PATH and the agent's own skills. No account, key or service to set up.
- **Lean.** Each checker reads one aspect of one skill and only its own files'
  diff. A push that would need too many checkers is refused as "too big"
  before any money is spent.
- **Evidence-only blocks.** The judge refuses a push only for a real problem
  with evidence. Everything else is a warning that reaches the agent after the
  push.
- **Non-blocking agent.** A hook has seconds; a review takes minutes. The judge
  runs in the background and the agent re-runs the same command for its
  verdict.

## Flow

```
git push (Bash / PowerShell tool call)
  │
  ▼  PreToolUse: angry-bear judge hook claude
  ├─ not a push / judge disabled / ANGRY_BEAR_JUDGE=1 ............ allow
  ├─ no skill map and no instruction files ....................... allow
  ├─ push names another branch ................................... deny
  ├─ nothing new since the last judged HEAD ...... last verdict again
  ├─ Port-of trailer, identical to a passed source ............... allow
  ├─ only edits of plans already in the base ..................... allow
  ├─ no changed file maps to a skill ............................. allow
  ├─ no skill map ─► no checkers, the root judge alone (see below)
  ├─ plan checkers ─► over budget ......... deny "task too big, split it"
  ├─ verdict cached for this exact change ...... pass: allow / fail: deny
  ├─ lock held (a run in progress) ................. deny "still checking"
  └─ write job, take the lock, start `angry-bear judge run <job>` in the
     background ...................... deny "started; run the command again"

angry-bear judge run <job>      (detached)
  ├─ checkers (checker model and effort), at most `concurrency` at once
  │    └─ waste guard: stop when spend > 2× estimate or one checker > 5× average
  ├─ parent judge (parent model and effort) with every finding, the skills' principles
  │   and the repository's instruction files (see below)
  └─ write the verdict file, release the lock

PostToolUse: angry-bear judge hook claude
  └─ the warnings of the push that just ran reach the agent, once
```

## What is judged

- **The pushed change.** The first push of a branch is judged against its merge
  base with `origin/HEAD`, `origin/main` or `origin/master`. Later pushes are
  judged from the HEAD the judge last judged on that branch, so each push is
  judged once.
- **Commits are never judged**, only pushes.
- **The skill map** maps paths to skills. By default it comes from the
  repository's angry-bear rules: every rule with a path and a skill, no
  command, and a tool of `Edit`, `Write`, `MultiEdit` or `*` (the default of
  `angry-bear add`). A `judge.skill_map` list in `config.json` replaces it.
- **Skills** are read from `SKILL.md` files in `judge.skill_dirs` (default: the
  repository's `skill_paths` and `~/.claude/skills`).
- **Plans and specs** (`judge.plan_paths`, off by default) get the skills of
  the paths named in backticks in the lines the push changes (never the rest
  of the plan), plus `judge.plan_skills`.

## Root-only mode

A repository with no skill map (no `judge.skill_map`, no file check rule as
above, no `plan_skills`) is judged by its instruction files alone. When
it has a root `AGENTS.md` or `CLAUDE.md`, or picked files, the push starts no
checker: one parent session judges every changed file still in the push
against those files, with the same severity rules and output, and no skill
principles. Lock files (`package-lock.json`, `pnpm-lock.yaml`, `yarn.lock`,
`go.sum`, `Cargo.lock`, `poetry.lock`, `uv.lock`, `Gemfile.lock`,
`composer.lock`), files under a `vendor/` or `node_modules/` folder, and files
`.gitattributes` marks `linguist-generated` or `-diff` are not judged: the
start message and the run page name them, and a push of only such files is
allowed. The hook's start message says "root judge only: no files are mapped
to skills", and the run page shows the root judge wired straight to the
parent. The estimate is one parent session; the waste guard writes an
error verdict when that session costs more than five times its estimate.
`angry-bear judge plan` reports the same plan: no checkers, the parent
estimate, and the skipped files. With no instruction files either, the push
is allowed unjudged.

## Models and effort

Every session runs `claude --model <model> --effort <effort>`. Both the
checkers and the parent judge default to `claude-opus-5-5` at `medium` effort.
`checker_model` and `parent_model` take only `claude-opus-5-5` (Opus 5.5),
`claude-sonnet-5-5` (Sonnet 5.5), `claude-haiku-5-5` (Haiku 5.5) or
`claude-fable-5-2` (Fable 5.2). `checker_effort` and `parent_effort` take
`low`, `medium`, `high`, `xhigh` or `max`. Any other value, a model alias such
as `sonnet` included, is an error: the judge refuses pushes and the console
refuses the save until it is fixed. Each run records the models and efforts it used, and
the console's run page shows them on each checker and on the parent judge.

## Checkers and the budget

A skill is split into aspects: one per `###` section, and one per `##` part
that has its own text. A `## Principles` part goes to the parent judge, not to
a checker.

For each group of files (groups keep the diff each checker reads under
`max_diff_bytes`), every skill a file falls under gets **one reviewer**,
holding all its aspects and only that skill's files, whatever their size. A
repository that wants per-aspect splitting sets `merge_under_lines`: a skill
whose files change more lines is then one checker per aspect.

The estimate is the logged average cost per checker (a merged checker at 1.5×)
plus a parent, averaged over the sessions that ran at the configured model and
effort (`checker_model` / `checker_effort`, `parent_model` / `parent_effort`);
the first runs on a model use its built-in session cost until real costs are
logged ($0.45 for Opus 5.5 and Fable 5.2, $0.17 for Sonnet 5.5 and Haiku 5.5).
`judge plan` and the hook's start message show the same estimate, and the waste
guard measures against it. There is no cost cap by default: a big push's cost
is paid and logged. A push over `max_checkers` (12, which one reviewer per skill rarely
reaches), or over `max_usd` when one is set, is refused, listing the files by
skill and how to split the work. The run itself stops when the
checkers spend more than twice their estimate or one checker costs more than
five times the average. The waste guard writes an error verdict and the parent
never runs.

## Line numbers

Each checker reads a numbered diff: every hunk line starts with its line number
in the **new** file (`  12 | +code`; a removed line has none). The prompts tell
the checker and the parent to report that number, never a position in the diff.
The console shows the same numbers.

## Instruction files

The parent judge reads the repository root's `AGENTS.md` and `CLAUDE.md`
(each if present), then the files picked for the project in
[`judge_context`](configuration.md#judge_context-object), in that order. A
file read twice (a symlink to another, or the same text) is kept once, and
`@file` imports are not followed. A picked file missing from the checkout is
skipped and listed as missing on the run page; it never refuses the push.
Together the files may hold at most 200 KB (204800 bytes): over that the push
is refused, naming each file and its size, because nothing is truncated.
A root `AGENTS.md` or `CLAUDE.md` that is a symlink to a file outside the
repository refuses the push.

## Severity

Every violation has a severity:

- **block** — only for (a) a correctness bug or an unrequested behaviour
  change, (b) a data-safety or security risk, (c) a clear violation of a
  written skill rule or a principle in the repository's instruction files, or (d) a plan that cannot
  be executed as written. It must carry `evidence`; without it, it counts as a
  warning.
- **ask** — the change follows a recorded instruction of the user that
  contradicts a rule. The push is refused with the question to ask the user.
- **warn** — everything else. Never blocks; reaches the agent after the push
  through the PostToolUse hook.

The policy text is configurable (`judge.severity_policy`).

## Follow-up rounds

After a refusal, the next push of the same session is a follow-up. Checkers
judge only the delta from the refused HEAD to the new HEAD. The parent checks
whether each earlier violation is fixed. Nothing new is hunted in lines the
fix did not change.

## Override

A push carrying git's push option `angry-bear-override` (`-o
angry-bear-override`, `-oangry-bear-override`, `--push-option=…` or
`--push-option …`, anywhere among the push's arguments) is let through: the
judge starts no run, waits for none and ignores an open refusal. It lets
through any push, including `--all` or another branch: the HITL hook is the
guard. Only that
exact value counts; other `-o` values are passed to git and ignored, and the
text in a branch name, path or quoted string (a commit message) does not
count. A command with several pushes is let through only when every push
carries the option, and a git push inside a quoted string or backticks
(`bash -c '…'`, `"$(…)"`) cancels the override.

The override is logged in `judge.log` and recorded as a run of its own
(`run.json` with `override`: the command and how many violations of the
branch's open refusal it let through; no events). The console lists it as
**Overridden** and the anger score does not count it. The override clears the
branch's open refusal for every session and marks the overridden HEAD as
judged (the user accepted it): the next push without the option is judged
normally on what is new since that HEAD, not as a follow-up.

Every refusal ends with: "To push anyway, ask the user, then run the same
command with `-o angry-bear-override`." angry-bear asks no one itself; a
separate HITL hook, such as a Bluebear policy rule matching
`git push.*angry-bear-override` with action `ask`, asks the user. Without
one, the push simply goes through.

## Caching, lock and background run

- The **verdict key** is a SHA-256 of the change, its files, the text of its
  skills and, on a follow-up, the earlier violations. The same change pushed
  again reads its verdict; a changed skill re-judges.
- A **lock file** per key keeps one run per change. A lock older than the
  timeout is taken over.
- The run is **detached** (`angry-bear judge run <job>`); the hook returns at
  once.

## Port-of shortcut

A commit with the trailer `Port-of: <source checkout> <base>..<head>` says the
push copies a change that already passed. When the source range is merged
into the source's `origin/main` or `origin/master`, or the judge recorded it as
passed, files whose added and removed lines are identical to the source's are
not judged. The source's root `package.json` name may differ from this one's.

## State

All state lives in `judge.state_dir` (default `~/.angry-bear/judge/`): the
log (`judge.log`, JSON lines with each session's cost), jobs, locks, verdicts,
diffs, and the per-branch and per-session records.

Each run is recorded under `runs/<id>/`: `run.json` (the plan), `events.jsonl`
(what each session did) and `checker-<n>.patch`, a copy of the numbered diff
checker `n` read. The state dir's own diffs are rewritten by the next push, so
the console reviews a checker's files from the run's copy. The last 50 runs are
kept. A run recorded before patches were kept has no `checker-<n>.patch`: the
console shows its findings without a diff.

Each checker prints one `FINDING: <file>:<line> <severity> <summary>` line as it
finds a violation, so the console shows it while the checker still works. Once
the parent judge gives its verdict, the verdict's violations are the findings.
A checker finding the verdict has no violation for is shown as **dropped by the
parent judge**. See [the console](../README.md#web-console).

## Agent boundary

The judge core (`internal/judge`) is agent-agnostic. It sees a normalized hook
input and calls a `Runner` interface. The Claude adapter supplies the runner
(the `claude` CLI, `-p --output-format json`, read-only tools, the prompt on
stdin), the PreToolUse and PostToolUse hook entries and the PostToolUse
context format.

## Not ported

These parts of the original, private judge depend on one person's setup:

- the check that a plugin (superpowers) is at its latest version, and its
  skills as plan checkers (`plan_skills` covers the general case);
- a separate Claude sign-in for the judge (`CLAUDE_CONFIG_DIR`);
- the parent's "one push per task of a plan" rule (available as
  `judge.require_plan`).
