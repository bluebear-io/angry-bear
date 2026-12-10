# Configuration Reference

This document provides a complete reference for all angry-bear configuration files, their fields, default values, and merge behavior.

## Config File Locations

| File | Location | Purpose |
|------|----------|---------|
| `skill_enforcement.json` | `~/.angry-bear/skill_enforcement.json` | User-level enforcement rules (apply to all projects) |
| `skill_enforcement.json` | `.angry-bear/skill_enforcement.json` | Project-level enforcement rules (shared via version control) |
| `config.json` | `.angry-bear/config.json` | Project-level global settings (skill paths, TTL, ignore patterns) |
| `config.json` | `~/.angry-bear/config.json` | Machine defaults, including `skipped_projects` |
| `config.json` | `~/.angry-bear/repos/<hash>-<slug>/config.json` | One project's overrides of the machine defaults ([Projects](#projects)) |
| `project.json` | `~/.angry-bear/repos/<hash>-<slug>/project.json` | The project registry entry ([Projects](#projects)) |
| `state/` | `.angry-bear/state/` | Session state files (auto-managed, should be gitignored) |

User-level configs live in `~/.angry-bear/`. Project-level configs live in `.angry-bear/` at the project root. angry-bear resolves the project root by walking up from the current directory looking for `.git` (a directory in a clone, a file in a linked worktree), and falls back to the current directory itself.

---

## `skill_enforcement.json`

This file defines which skills must be loaded before specific tools can operate on specific file paths. It is the core configuration file for angry-bear enforcement.

### Schema

```json
{
  "version": 1,
  "tools": [
    {
      "tool": "<tool-name>",
      "path": "<glob-pattern>",
      "skill": "<skill-name>",
      "agent": "<agent-name>"
    }
  ]
}
```

### Fields

#### `version` (int, required)

Config schema version. Must be `1`. Future versions may introduce breaking changes with migration tooling. angry-bear returns an error for any version other than `1`.

#### `tools` (array of objects)

An array of enforcement rules. Each rule specifies a combination of tool, file path, skill, and agent that must be satisfied.

##### `tool` (string)

Tool name to match. Matching is exact and case-sensitive.

Valid values:
- `Edit` -- file editing tool
- `Write` -- file writing tool
- `Bash` -- shell command execution
- `Read` -- file reading tool
- `Glob` -- file search tool
- `Grep` -- content search tool
- `Agent` -- sub-agent invocation
- `Skill` -- skill loading (used internally for detection)
- `*` -- matches all tools
- `""` (empty string) -- matches all tools

##### `path` (string)

Glob pattern for file paths. Uses `doublestar` syntax that supports `**` for recursive directory matching.

- Relative patterns (not starting with `/` or `**/`) are automatically prefixed with `**/` so they match at any depth in the project tree.
- `*` or `""` (empty string) matches all files.
- File paths from agent input are normalized to project-root-relative, forward-slash format before matching.

Examples:
- `**/*.go` -- all Go files at any depth
- `*.go` -- normalized to `**/*.go` (same effect)
- `internal/**` -- all files under `internal/`
- `stacks/*.ts` -- normalized to `**/stacks/*.ts`
- `*` -- all files

##### `skill` (string, required)

Name of the skill that must have been invoked in the current session before this tool+path combination is allowed. This must match the skill name as discovered by the scanner (from YAML frontmatter or directory name).

##### `agent` (string)

Scope this rule to a specific agent. Matching is exact.

Valid values:
- `claude` -- applies only to Claude Code sessions
- `cursor` -- applies only to Cursor sessions
- `*` -- matches all agents
- `""` (empty string) -- matches all agents

### Examples

**Block all Go file edits without the go-coding skill:**

```json
{
  "version": 1,
  "tools": [
    {
      "tool": "Edit",
      "path": "**/*.go",
      "skill": "go-coding-standards",
      "agent": "*"
    }
  ]
}
```

**Block all writes in the infrastructure directory without the infra skill:**

```json
{
  "version": 1,
  "tools": [
    {
      "tool": "Write",
      "path": "stacks/**",
      "skill": "sst-architect",
      "agent": "*"
    }
  ]
}
```

**Block all tools for all agents without the onboarding skill:**

```json
{
  "version": 1,
  "tools": [
    {
      "tool": "*",
      "path": "*",
      "skill": "onboarding",
      "agent": "*"
    }
  ]
}
```

**Scope a rule to Claude Code only:**

```json
{
  "version": 1,
  "tools": [
    {
      "tool": "Edit",
      "path": "**/*.py",
      "skill": "python-standards",
      "agent": "claude"
    }
  ]
}
```

---

## `config.json`

This file configures global angry-bear behavior: where to find skills, how long session state lives, and which directories to ignore in the TUI.

### Schema

```json
{
  "skill_paths": ["<directory>"],
  "state_ttl_hours": 24,
  "default_agent": "*",
  "ignore_patterns": ["<directory-name>"]
}
```

### Fields

#### `skill_paths` (array of strings)

**Default:** `[".claude/skills"]`

Directories to scan for skill definitions. The scanner looks for `SKILL.md` files (Claude Code skills) and `.mdc` files (Cursor rules) within these directories and their subdirectories.

Relative paths are resolved from the project root. Absolute paths are used as-is.

```json
{
  "skill_paths": [".claude/skills", ".cursor/rules", "docs/skills"]
}
```

#### `state_ttl_hours` (int)

**Default:** `24`

Number of hours before session state files expire and become eligible for pruning. When a session state file's modification time exceeds this TTL, it is removed during the next prune cycle.

Pruning happens automatically (throttled to at most once per hour) after each hook invocation, or manually via `angry-bear clean`.

#### `default_agent` (string)

**Default:** `"*"`

Default agent name used when auto-detection from stdin JSON fails and the `--agent` flag is not provided. In practice, auto-detection succeeds for Claude Code and Cursor, so this is a fallback for custom integrations.

#### `ignore_patterns` (array of strings)

**Default:** `[".git", "node_modules", "vendor", "dist", ".next", "__pycache__", ".venv", "build", "target"]`

Directory names to hide in the TUI tree picker when browsing for file paths. These are matched by directory name (not glob pattern) -- a value of `"node_modules"` hides any directory named `node_modules` at any depth.

#### `skipped_projects` (array of strings)

**Default:** absent

[Project keys](#projects) angry-bear leaves alone. For a skipped project the hook allows every call and records nothing, and the judge never runs. Only the machine `~/.angry-bear/config.json` holds it: the Projects page of the web console edits it (a sorted, unique list), and a project's own `config.json` never has one.

#### `judge_context` (object)

**Default:** absent

Per [project key](#projects), the files the commit judge's parent judge reads
after the root `AGENTS.md` and `CLAUDE.md`, as clean paths relative to the
repository root, for example `{"acme/api": ["docs/style.md"]}`. The console
refuses to save a path that is absolute or leaves the root; one written into
the file by hand makes the judge refuse every push of that project until it
is fixed. Only the machine
`~/.angry-bear/config.json` holds it. In a repository with no skill map these
files, with the root ones, are all the judge reads: see
[root-only mode](judge.md#root-only-mode) and
[instruction files](judge.md#instruction-files).

#### `judge` (object)

**Default:** absent (the commit judge is off)

Settings of the commit judge ([design](judge.md)). `angry-bear judge enable`
sets `judge.enabled` in `~/.angry-bear/config.json`. A repository's
`config.json` overrides the global object field by field. The Judge section
of the web console's Settings page edits these fields, except `skill_map` and
`severity_policy`.

| Field | Default | Description |
|-------|---------|-------------|
| `enabled` | `false` | Turn the judge on |
| `checker_model` | `"claude-opus-5-5"` | Model of each checker session (passed to `claude --model`): `claude-opus-5-5` (Opus 5.5), `claude-sonnet-5-5` (Sonnet 5.5), `claude-haiku-5-5` (Haiku 5.5) or `claude-fable-5-2` (Fable 5.2). Any other value, aliases such as `sonnet` included, is an error: the push is refused until it is fixed |
| `parent_model` | `"claude-opus-5-5"` | Model of the parent judge; same values |
| `checker_effort` | `"medium"` | Effort level of each checker session (passed to `claude --effort`): `low`, `medium`, `high`, `xhigh` or `max`. Any other value is an error, as for the models |
| `parent_effort` | `"medium"` | Effort level of the parent judge; same values |
| `max_checkers` | `12` | Most checkers one push may plan |
| `max_usd` | none | Cost cap per push; unset: a big push's cost is paid and logged |
| `concurrency` | `6` | Checkers run at once |
| `merge_under_lines` | none | Set it to split a skill whose files change more lines into one checker per aspect; unset: one reviewer per skill |
| `max_diff_bytes` | `1500000` | Most diff one checker reads; a larger file is refused |
| `timeout_minutes` | `15` | Bound of one session and of the lock |
| `severity_policy` | built in | Replaces the text that says what blocks and what warns |
| `state_dir` | `~/.angry-bear/judge` | Log, jobs, locks, verdicts |
| `skill_map` | from rules | `[{"path": "<glob>", "skill": "<name>"}]`; empty: the `Edit` / `Write` rules |
| `skill_dirs` | `skill_paths` + `~/.claude/skills` | Where `<skill>/SKILL.md` is looked up |
| `ignore_skills` | `[]` | Skills never judged |
| `plan_paths` | `[]` | Globs of plan and spec files |
| `plan_skills` | `[]` | Skills that judge every plan file |
| `require_plan` | `false` | The parent refuses code no plan task covers |
| `claude_bin` | `"claude"` | The CLI that runs the sessions |

```json
{
  "judge": {
    "enabled": true,
    "max_usd": 2,
    "plan_paths": ["docs/plans/*.md"],
    "plan_skills": ["plan-standards"]
  }
}
```

---

## Projects

angry-bear identifies a repository by a **project key**:

- With an `origin` remote, the key is the remote's `org/repo` slug (for example `bluebear-io/angry-bear`), whatever the host, protocol or `.git` suffix. Every checkout of the remote is one project: clones, linked worktrees and extra copies all share it.
- Without a remote, the key is the checkout's cleaned absolute path. Each checkout is its own project.

The project root is the nearest parent directory with a `.git` directory (a clone) or a linked worktree's `.git` file. A submodule has a `.git` file too, but it resolves to its superproject.

Every hook that runs in a project records it in the project registry, `~/.angry-bear/repos/<hash>-<slug>/project.json` (for a project without a remote, `~/.angry-bear/repos/path-<hash>-<folder>/project.json`). The hash is the first 8 hex characters of the SHA-256 of the key, and `/` in the slug becomes `-`. The file holds:

| Field | Meaning |
|-------|---------|
| `key`, `name` | The project key and its display name (the folder name for a path key) |
| `roots` | The checkouts hooks ran in; a checkout that no longer exists is dropped at the next hook |
| `last_hook` | Time of the latest hook per agent |
| `root_hook` | Time of the latest hook per checkout |

A hook rewrites the file only when something changed: a new or removed checkout, or a hook time over a minute old. The web console lists these projects and needs no other setup.

### Per-project config

A project with a remote also has `~/.angry-bear/repos/<hash>-<slug>/config.json`. Its non-empty fields override the machine `config.json`, and the hooks read it for that project. A zero or empty value cannot clear a machine value, and `judge` merges field by field. The web console writes it from Settings with one project selected: it saves only the values that differ from the machine defaults, so every other value keeps following the machine. It rejects a value the merge cannot express, such as clearing a machine value. A project without a remote has no such file, and the console shows its settings read-only.

---

## Config Merge Behavior

Rules from all config sources accumulate. angry-bear loads configs in this order:

1. **User-level:** `~/.angry-bear/skill_enforcement.json`
2. **Project-level:** Walk up from the current directory, collecting `.angry-bear/skill_enforcement.json` files at each level, stopping at the filesystem root or user home directory.

All discovered rules apply simultaneously. There is no override or priority mechanism. If two rules match the same tool+path+agent combination but require different skills, both skills must be loaded before the operation is allowed.

Each rule tracks its source file path. You can see which file each rule came from via `angry-bear status`.

---

## `.gitignore` Recommendations

The `angry-bear init` command automatically adds `.angry-bear/state/` to your `.gitignore`. If you set up angry-bear manually, add this entry yourself:

```gitignore
# angry-bear state (generated, do not commit)
.angry-bear/state/
```

The following files **should be committed** to version control so enforcement rules are shared with the team:

- `.angry-bear/skill_enforcement.json` -- enforcement rules
- `.angry-bear/config.json` -- global settings

---

## Environment-Specific Notes

- **File locking:** Uses `gofrs/flock` for advisory file locks, which works on macOS, Linux, and Windows.
- **Path normalization:** File paths are normalized to forward slashes internally. Both forward slashes and backslashes in agent input are handled correctly.
- **State file permissions:** State files are created with `0600` permissions (owner read/write only).
- **Atomic writes:** State file writes use `natefinch/atomic` to prevent partial/corrupt files on crash.
