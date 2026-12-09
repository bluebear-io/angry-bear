# angry-bear

<p align="center">
  <img src="assets/logo.png" alt="angry-bear" width="400">
</p>

[![CI](https://github.com/bluebear-io/angry-bear/actions/workflows/ci.yml/badge.svg)](https://github.com/bluebear-io/angry-bear/actions/workflows/ci.yml)
[![Coverage](https://img.shields.io/badge/coverage-80%25-brightgreen)](https://github.com/bluebear-io/angry-bear)
[![License](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

**Enforce skill-loading requirements for AI coding agents.**

angry-bear prevents AI coding agents (Claude Code, Cursor, and more) from modifying files — or running commands like `git`, `aws`, or `terraform` — until required skills have been loaded in the current session. It works as a pre-tool-use hook that checks enforcement rules and blocks operations when required skills are missing.

## Install

```bash
# Homebrew (recommended)
brew tap bluebear-io/angry-bear
brew trust bluebear-io/angry-bear   # Homebrew 6.0+ requires trusting third-party taps (one-time)
brew install angry-bear

# Go (requires $GOPATH/bin on your PATH)
go install github.com/bluebear-io/angry-bear/cmd/angry-bear@latest

# From source
git clone https://github.com/bluebear-io/angry-bear.git
cd angry-bear && make install
# Binary installed to $GOPATH/bin — ensure it's on your PATH:
# export PATH="$HOME/go/bin:$PATH"  # add to ~/.zshrc or ~/.bashrc
# Windows (PowerShell): $env:Path += ";$env:USERPROFILE\go\bin"
```

## Quick Start

```bash
cd your-project
angry-bear add go-standards --tool Edit,Write --path "**/*.go"
# ✓ Hooks installed for claude
# ✓ Hooks installed for cursor
# Added 2 rules for skill "go-standards"
```

Hooks auto-install on first use. When an agent tries to edit a Go file without loading `go-standards`:

```
Blocked by angry-bear skill enforcement.
Required skills not loaded: "go-standards".
Load them by running: /go-standards
```

The agent loads the skill, retries, and succeeds.

## CLI Reference

### `angry-bear add` — Add enforcement rules

```bash
angry-bear add                    # Interactive mode — pick skill, tools, paths, commands, agents
angry-bear add <skill> [flags]    # One-liner — cartesian product of tools × paths × commands × agents
```

| Flag | Default | Description |
|------|---------|-------------|
| `--tool` | `*` | Comma-separated: `Edit`, `Write`, `Bash`, `Read`, `Glob`, `Grep`, `Agent`, `*` |
| `--path` | `**` | Comma-separated glob patterns |
| `--command` | _(empty)_ | Comma-separated command patterns to gate (e.g. `git`, `aws`, `terraform*`); empty matches any command |
| `--agent` | `*` | `claude`, `cursor`, `*` (all) |
| `--repo` | `false` | Save to `{project}/.angry-bear/` (shared via git) instead of machine config |

```bash
angry-bear add sst-architect --tool Edit,Write --path "stacks/**"
angry-bear add linear                                            # all tools, all paths
angry-bear add testing --path "**/*_test.go,**/test_*.py"        # multiple patterns
angry-bear add git-workflow --tool Bash --command git            # load git skill before running git
angry-bear add cloud-ops --tool Bash --command "aws,terraform*"  # gate aws/terraform commands
angry-bear add go-standards --tool Edit --path "**/*.go" --repo  # shared with team via git
```

Command rules enforce skills on the **commands** an agent runs, not just file edits. `--command git` requires the skill before any `git` invocation (including inside compound commands like `git add . && git commit`); glob patterns such as `terraform*` are supported. Leaving `--command` empty keeps the classic file/tool-based behavior.

### `angry-bear rules` — List rules

```bash
angry-bear rules                    # table format with [repo]/[machine] source labels
angry-bear rules --skill linear     # filter by skill
angry-bear rules --json             # JSON for scripting
```

Rules from both repo-level (`{project}/.angry-bear/`) and machine-level (`~/.angry-bear/repos/`) sources are merged and displayed with their origin.

### `angry-bear rm` — Remove rules

```bash
angry-bear rm <skill>                           # all rules for a skill
angry-bear rm go-standards --tool Bash           # specific matches only
angry-bear rm testing --path "**/*_test.go"
angry-bear rm go-standards --repo               # remove from repo config (shared via git)
```

### `angry-bear enable` / `disable` — Hook management

```bash
angry-bear enable     # Install hooks into Claude + Cursor configs
angry-bear disable    # Remove ALL angry-bear hooks (stops enforcement)
```

Rules are preserved when disabled. `enable` re-activates.

### `angry-bear judge` — Commit judge

```bash
angry-bear judge enable              # Turn the judge on and install its hooks
angry-bear judge disable             # Turn it off and remove its hooks
angry-bear judge status              # Its settings for this repository
angry-bear judge plan <base> <head>  # The checkers a push would plan (dry run)
```

See [Commit judge](#commit-judge).

### `angry-bear console` — Web console

```bash
angry-bear console            # Serve the console on a free loopback port and open it
angry-bear console --port 4321
angry-bear console --no-open  # Print the URL without opening the browser
```

See [Web console](#web-console).

### `angry-bear status` — Project overview

Shows enforcement rules, active sessions with loaded skills, discovered skill definitions, and detected agent integrations.

### `angry-bear doctor` — Health check

Checks config validity, hook installation, state directory, binary on PATH, and skill paths. Each failure includes a fix hint.

### `angry-bear clean` — Session cleanup

```bash
angry-bear clean                    # remove expired sessions (TTL-based)
angry-bear clean --all              # remove ALL sessions
angry-bear clean --session <id>     # remove specific session
```

### `angry-bear version`

```bash
angry-bear version
# angry-bear version v0.9.0 (commit: 7b7af12, built: 2026-04-16T10:38:11Z)
```

### `angry-bear completion` — Shell completions

```bash
angry-bear completion zsh > "${fpath[1]}/_angry-bear"     # Zsh
angry-bear completion bash > /etc/bash_completion.d/angry-bear  # Bash
angry-bear completion fish > ~/.config/fish/completions/angry-bear.fish  # Fish
```

Tab-completes skill names, tool names, and agent names.

### Global Flags

| Flag | Description |
|------|-------------|
| `--config <path>` | Override config file path |
| `--verbose` | Debug logging to stderr |

## Interactive TUI

```bash
angry-bear    # launches the TUI
```

### Dashboard Keys

| Key | Action |
|-----|--------|
| `↑↓` | Navigate within panel |
| `Tab` / `Shift+Tab` | Cycle panels: skills → rules → logs |
| `←→` | Switch panels |
| `Enter` / `a` | Add rules for selected skill |
| `t` | Cycle tool on selected rule |
| `p` | Edit path inline |
| `g` | Cycle agent on selected rule |
| `d` | Delete selected rule |
| `y` | Duplicate selected rule |
| `s` | Save to disk |
| `c` | Settings page |
| `P` | Switch project |
| `q` | Quit |

### Event Log Keys

| Key | Action |
|-----|--------|
| `f` | Filter mode (`←→` select column, `↑↓` cycle values) |
| `Esc` | Clear all filters |
| `PgUp/Dn` | Page through logs |
| `Home/End` | Jump to top/bottom |
| `Enter` | Jump to skill that caused event |

### Rule Editor Keys

| Key | Action |
|-----|--------|
| `↑↓` | Navigate within section |
| `Tab` | Next section (TOOLS → PATHS → AGENTS) |
| `Space` | Toggle selection |
| `→` / `Enter` | Expand directory |
| `←` | Collapse / parent |
| `s` | Save |
| `Esc` | Cancel |

### Settings Keys

| Key | Action |
|-----|--------|
| `↑↓` | Navigate |
| `←→` | Cycle values (checkout path) |
| `Enter` | Edit value |
| `g` / `p` | Switch global / project config |
| `Esc` | Save and exit |

## Web console

`angry-bear console` serves a web console on `127.0.0.1` and opens it in your browser. It updates live as hooks fire and the judge works. Stop it with Ctrl-C.

angry-bear detects every repository where its hooks have run (Claude Code, Cursor), so there is no project to configure.

**Pages**

| Page | Route | Shows |
|------|-------|-------|
| Overview | `/` | Hook health, recent events, the latest judge run |
| Skills | `/skills`, `/skills/<name>` | Every skill in one table, with its project, the files it checks and the agents that loaded it; a skill's page shows its `SKILL.md` |
| Events | `/events` | The hook event log, newest first |
| Judge | `/judge`, `/judge/<run>` | Every push the commit judge checked, and one run's live page |
| Projects | `/projects`, `/projects/<key>` | The detected repositories and their skip switch; a project's page edits which files each skill checks and the root judge's context files |
| Settings | `/settings` | Enforcement and commit judge settings, per project or machine-wide |

**Header**

- **Global filter:** Project, Agent and Time range (Last 24 hours or Last 7 days). Every page except Projects follows it. The default is everything. It persists for the browser session. A skipped project cannot be selected.
- **Agent health:** a badge per agent: live (a hook fired in the last 15 minutes), idle (installed, no recent hook) or not installed.
- **Bear and anger bar:** the bear gets angrier with violations in the last 24 hours for the selected projects and agents (the time range does not apply). Each hook BLOCK counts 1, and so does each violation that refuses a judge push. Warnings, passes, errored runs and overridden pushes count 0. The levels are calm (0), grumpy (1 to 4), angry (5 to 9) and furious (10 or more).

**Projects.** Each row shows the repository, its last hook, its agents and its skill count. The switch skips a repository: angry-bear stops completely for it, with no rules, no judge, nothing recorded, and its old events and runs leave every view. Skipped repositories are stored in `~/.angry-bear/config.json` as `skipped_projects`.

**Project page.** Click a repository's row to open its page (the switch only skips it). **Skills in this project** lists each skill the project loads, with the files it checks and where each check is saved: in the repo (`.angry-bear/`, shared via git) or on this machine. A skill from your user-level folders is marked **global**. **Check files with a skill** opens a file picker over the repository's files (tracked, plus untracked files that git does not ignore): pick a file, or a folder to check every file in it. Choose the skill and where to save the check. **Custom pattern** takes any path pattern instead, such as `cmd/**/*_test.go`. Editing a check uses the same form, and removing one asks first. A check is the same as `angry-bear add <skill> --tool Edit,Write --path <pattern>`, and removing it the same as the matching `angry-bear rm`. The page also lists the checks other rules make, such as one from `angry-bear add` with its default `--tool "*"`; removing or editing such a check changes all of its rules, and each keeps its tool and agent. When `judge.skill_map` is set, it replaces these checks for the commit judge. A repository without a git remote has no machine-level rules, so the this machine choice is turned off, with that reason. **Root judge context** shows `AGENTS.md` and `CLAUDE.md`, which the root judge always reads (or "not found"), and the files you picked for it. **Pick files** chooses more files with the same picker; a picked file that is gone from the checkout shows as "missing".

**Skills.** One table lists the skills of the projects the global filter selects: Skill, Project, Checks files and Loaded by. A skill from your user-level folders shows the project **global** and appears once, with the files it checks in every selected project. Click a row to open the skill's page. It shows the skill's `SKILL.md` as formatted text (without its frontmatter; the description is shown instead), the project, and **Edit checks on the project page**, which opens that project's page. Raw HTML in a `SKILL.md` is not rendered. Checks are edited only on the project page.

**Settings.** With no project selected, you edit the machine defaults. With one project that has a git remote, you edit that repository's overrides, and only values that differ from the machine defaults are saved. With several projects, or a repository without a remote, settings are read-only. The Judge section holds every commit judge setting: on or off, the checker and parent models (Opus 5.5, Sonnet 5.5, Haiku 5.5 or Fable 5.2) and effort levels, and the budget and limits.

**Judge run page.** A run shows a flow graph: checker nodes wired into the parent judge and its verdict card. Each checker shows speech bubbles for what it reads and finds. A header shows the run's cost and elapsed time, and a live feed lists every step. A run that was let through with `-o angry-bear-override` is listed as **Overridden**.

**Checker review.** Click a checker to review it like a pull request. The drawer lists each file the checker was given. A file with findings starts open and a passed file starts collapsed. A file shows its diff, numbered by the new file, with each finding under the line it names. Findings without a line, or outside the diff, appear as file comments. Each file header lists the rules it **Violates**. A finding the parent judge left out of its verdict is dimmed and marked "dropped by the parent judge". The drawer also shows the rule text the checker judged against. A run recorded before the judge kept checker patches shows the findings without a diff and says so.

| Flag | Description |
|------|-------------|
| `--port <n>` | Port to listen on; by default a free port. A port in use is an error |
| `--no-open` | Print the URL without opening the browser |
| `--dev <url>` | Proxy page requests to a web dev server (for console development) |

The printed URL carries a per-launch token: the console needs it to change rules or settings.

Release and Homebrew binaries include the console. A plain `go install` build does not, and `angry-bear console` says so: build from source with `make build` (or `make install`), which builds the web console first and needs Node 24.

## How It Works

```
AI Agent (Claude Code / Cursor)
    |
    | PreToolUse event (JSON via stdin)
    v
angry-bear hook
    |
    +-- Parse input (adapter normalizes agent-specific format)
    +-- Check skill invocation → record in session state
    +-- Load enforcement rules
    +-- Load session state (check loaded skills + TTL)
    +-- Evaluate: ShouldBlock(rules, tool, path, command, agent, skills)
    |
    +-- Allowed → agent proceeds
    +-- Blocked → "Load skill by running: /skill-name"
```

### Rule Sources: Repo vs Machine

Rules can live in two places:

| Source | Location | Shared? |
|--------|----------|---------|
| **Repo** | `{project}/.angry-bear/skill_enforcement.json` | Yes — committed to git, shared with team |
| **Machine** | `~/.angry-bear/repos/{hash}/skill_enforcement.json` | No — local to this machine |

Use `--repo` with `add` and `rm` to manage repo-level rules. Repo rules take precedence when both sources define the same rule.

### Data Storage

```
{project}/.angry-bear/                # repo-level (committed to git)
  skill_enforcement.json              #   shared enforcement rules

~/.angry-bear/                        # machine-level (local only)
  config.json                         # global defaults
  events.log                          # enforcement log
  repos/{hash}-{slug}/                # per-repo
    skill_enforcement.json            #   machine-only rules
    config.json                       #   config overrides (the console writes only values that differ from the machine defaults)
    project.json                      #   detected project: roots, agents, last hook
    state/{session}.json              #   loaded skills
    preferences.json                  #   preferred checkout
```

See [docs/HIGHLEVEL.md](docs/HIGHLEVEL.md) for the complete architecture.

## Configuration

### `skill_enforcement.json`

```json
{
  "version": 1,
  "tools": [
    { "tool": "Edit", "path": "**/*.go", "skill": "go-standards", "agent": "*" },
    { "tool": "Bash", "command": "git", "skill": "git-workflow", "agent": "*" }
  ]
}
```

Each rule's conditions (`tool`, `path`, `command`, `agent`) are optional and AND-ed together; omit a field or use `*`/`**` to match anything. The `command` field gates command-running tools (e.g. Bash) so a skill can be required before an agent runs `git`, `aws`, `terraform`, etc.

### `config.json`

| Field | Default | Description |
|-------|---------|-------------|
| `skill_paths` | `[".claude/skills"]` | Dirs to scan for skills |
| `skill_ttl_minutes` | `0` | Skill expiry (0 = never) |
| `state_ttl_hours` | `24` | Session state retention |
| `default_agent` | `*` | Default agent for new rules |

## Commit judge

angry-bear's enforcement proves that the agent *loaded* the right skill. The
commit judge checks that a pushed change *follows* those skills. It is off by
default:

```bash
angry-bear judge enable
```

On every `git push` the agent makes, the judge:

1. maps the pushed files to skills (your `Edit` / `Write` rules, or
   `judge.skill_map`); a plan file gets only the skills of the paths named in
   the lines the push changes in it;
2. plans one reviewer per skill, holding all its aspects and only that
   skill's files, whatever their size, and refuses the push as "too big,
   split it" when it would take more than 12 reviewers (there is no cost cap:
   a big push's cost is paid and logged);
3. runs the checkers (6 at once) and then a parent judge, which also reads the
   root `AGENTS.md`, `CLAUDE.md` and the files picked in `judge_context`
   (200 KB at most in all), through your own
   `claude` CLI, in the background. Both run Opus 5.5 (`claude-opus-5-5`) at
   `medium` effort by default; `judge.checker_model` and `judge.parent_model`
   take `claude-opus-5-5`, `claude-sonnet-5-5`, `claude-haiku-5-5` or
   `claude-fable-5-2`, and `judge.checker_effort` and `judge.parent_effort`
   take `low`, `medium`, `high`, `xhigh` or `max`. The agent is told the
   judge started and to run the same command again;
4. refuses the push only for a **block** with evidence (a bug, a security or
   data risk, a clear rule break, a plan that cannot run) or an **ask** (your
   recorded instruction contradicts a rule). Everything else is a warning,
   handed to the agent after the push.

A repository with no skill map is judged in **root-only mode**: when it has a
root `AGENTS.md`, `CLAUDE.md` or picked files, one parent session judges the
whole push against them, with no checkers (lock, vendored and generated files
are skipped and named); without them the push is allowed.

After a refusal, the next push re-checks only the earlier findings and the
fix. Verdicts are cached by content, so the same change is not judged twice.
A commit with a `Port-of: <checkout> <base>..<head>` trailer that copies a
merged change unchanged is not judged again.

### Overriding the judge

To push past the judge, add the push option `angry-bear-override`:

```bash
git push -o angry-bear-override
```

The judge lets the push through without running, records it, and the console
lists it as **Overridden**; the bear does not count it. Every refusal tells
the agent to ask you before it overrides. angry-bear asks nothing itself: to
be asked, add a personal policy rule in the Bluebear app with trigger type
`command`, matcher `command_regex` = `git push.*angry-bear-override` and
action `ask`. Without such a rule, the push goes through. Details are in
[docs/judge.md](docs/judge.md#override).

Settings live under `judge` in `config.json`; see
[docs/configuration.md](docs/configuration.md#judge-object). The design is in
[docs/judge.md](docs/judge.md).

## Supported Agents

| Agent | Hook Config | Deny Format |
|-------|------------|-------------|
| Claude Code | `~/.claude/settings.json` | Exit 0 + JSON |
| Cursor | `~/.cursor/hooks.json` | Exit 2 + JSON |
| Custom | Implement `HookAdapter` | Your format |

## Troubleshooting

### `angry-bear: command not found`

```bash
export PATH="$HOME/go/bin:$PATH"  # add to ~/.zshrc
```

### Hook not firing?

```bash
angry-bear doctor        # check "Hook installed" lines
angry-bear enable        # reinstall hooks
```

Check `~/.claude/settings.json` → `hooks.PreToolUse` for a angry-bear entry. Note: `settings.local.json` permission entries are NOT hooks.

### Rules not showing?

Run from within the project directory (needs a `.git` directory or a linked worktree's `.git` file to find the project root).

### Agent blocked but shouldn't be?

```bash
angry-bear status        # check loaded skills
angry-bear clean --all   # reset sessions
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). All CI checks must pass, 80% minimum coverage.

## License

MIT — Copyright (c) Blue Bear Security. See [LICENSE](LICENSE).
