# Commit Judge — Implementation Plan

Design: [judge.md](judge.md). One PR: the judge core, its configuration, its
hook wiring for Claude Code, tests, and docs.

## Tasks

1. **Configuration** — `engine.JudgeConfig` under the `judge` key of
   `config.json`, merged global → repo like every other field. Defaults:
   `checker_model: sonnet`, `parent_model: opus`, `max_checkers: 12`,
   no cost cap, `concurrency: 6`, one reviewer per skill (no `merge_under_lines`),
   `max_diff_bytes: 1500000`, `timeout_minutes: 15`,
   `state_dir: ~/.angry-bear/judge`.
2. **Core (`internal/judge`)**, agent-agnostic:
   - push detection and target (`push.go`), the pushed change (`change.go`);
   - diff split, changed lines, groups (`diff.go`);
   - skills: aspects, skill map, plan paths (`skills.go`);
   - checker plan, estimate, budget refusal (`plan.go`);
   - verdict parsing, decision, messages, key (`verdict.go`);
   - per-branch and per-session state, follow-up delta (`state.go`);
   - prompts with the configurable severity policy (`prompts.go`);
   - Port-of shortcut (`port.go`);
   - background job with concurrency and waste guard (`job.go`);
   - the hook decision (`hook.go`).
3. **Claude adapter** — `ClaudeJudgeRunner` (the `claude` CLI), judge hook
   install / uninstall (PreToolUse and PostToolUse, matcher `Bash|PowerShell`),
   PostToolUse context output.
4. **CLI** — `angry-bear judge enable|disable|status|hook|run|plan`.
5. **Tests** — the behaviour of the original test suite, with git
   repositories in `t.TempDir()` and a fake runner; the Claude runner tested
   against a fake `claude` (the Go helper-process pattern).
6. **Docs** — README "Commit judge" section, `docs/configuration.md`,
   `docs/HIGHLEVEL.md`, CHANGELOG.

## Done when

| Item | Proof |
|------|-------|
| Lint is clean | `golangci-lint run` reports 0 issues |
| Tests pass with race detection | `go test -race ./...` passes |
| Coverage stays at or above 80 % | `go tool cover -func=coverage.out` total ≥ 80 % |
| Off by default | a test: no `judge.enabled` → the hook allows a push |
| Budget refusal | a test: a plan over `max_checkers` is refused, naming the split |
| Waste guard | a test: an expensive checker stops the run, parent never runs |
| Evidence-only blocks | a test: a block without evidence is a warning |
| Follow-up delta | a test: after a refusal, the job carries the delta file |
| Cache and lock | tests: a cached verdict answers; a held lock says "still checking" |
| Port-of | a test: an identical port of a merged change is allowed unjudged |

## Review fixes (PR #41)

| Fix | Test |
|-----|------|
| A refusal holds while the refused HEAD is still on the branch, whatever the next commit touches (an empty commit, only unjudged files) | `TestHookRefusalHoldsWhateverTheNextCommitTouches` |
| Port-of trusts only a pass the judge recorded in its store, never the source's origin/main (a local ref anyone can set; `ls-remote` would still trust merges the judge never saw) | `TestHookPortOf` |
| Only a tags-only push is skipped; git called by path (`/usr/bin/git`, `git.exe`) is matched; `--all`, `--branches` and `--mirror` are refused | `TestIsPush`, `TestPushTarget` |
| The lock lives for the whole job ((waves + 1) x the session timeout) and holds a token: a run releases only its own lock | `TestJobTimeout`, `TestLockToken`, `TestHookLockOutlivesOneSession`, `TestRunJobReleasesOnlyItsOwnLock` |
| Refusals are keyed by session, repository and branch | `TestStoreRefusalsAndWarnings`, `TestHookRefusalIsTheBranchs` |
| A settings load error blocks the push with the error | `TestHookConfigErrorBlocks` |
| Push option values (`-o`, `--push-option`, `--repo`, `--receive-pack`, `--exec`) are never read as the remote or a branch | `TestPushTarget` |

## Follow-ups (not in this PR)

- A Cursor runner and hook wiring (the core is agent-agnostic).
- A TUI page for the judge's settings and its log.
- `angry-bear disable` also removing the judge hooks.
