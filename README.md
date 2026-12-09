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

`angry-bear console` serves a web console on `127.0.0.1` and opens it in your browser. It shows skills and their rules, the hook event log, settings, and every commit judge run, live as the judge works. Click a checker on a run's page to review it like a pull request: each file it was given, its diff, and the findings under the lines they name. Stop it with Ctrl-C.

angry-bear detects every repository where its hooks have run (Claude Code, Cursor), so there is no project to configure.

- **Global filter:** every screen has a filter bar with Project, Agent and Time range (Last 24 hours or Last 7 days). The default is everything. The filter persists for the browser session.
- **Agent health:** each agent shows whether it is installed and whether it is live (a hook fired in the last 15 minutes).
- **Projects:** lists the detected repositories. The switch skips a repository: angry-bear stops completely for it, with no rules, no judge and nothing recorded. Skipped repositories are stored in `~/.angry-bear/config.json` as `skipped_projects`.
- **Settings:** with no project selected, you edit the machine defaults. With one project (that has a git remote) selected, you edit that repository's overrides, and only values that differ from the machine defaults are saved. With several projects, or a repository without a remote, settings are read-only.
- **Skills:** grouped by project. Adding a rule asks which repository it belongs to.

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
    config.json                       #   config overrides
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
3. runs the checkers (`sonnet`, 6 at once) and then a parent judge (`opus`)
   through your own `claude` CLI, in the background. The agent is told the
   judge started and to run the same command again;
4. refuses the push only for a **block** with evidence (a bug, a security or
   data risk, a clear rule break, a plan that cannot run) or an **ask** (your
   recorded instruction contradicts a rule). Everything else is a warning,
   handed to the agent after the push.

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

Run from within the project directory (needs `.git/` to identify the repo).

### Agent blocked but shouldn't be?

```bash
angry-bear status        # check loaded skills
angry-bear clean --all   # reset sessions
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). All CI checks must pass, 80% minimum coverage.

## License

MIT — Copyright (c) Blue Bear Security. See [LICENSE](LICENSE).
