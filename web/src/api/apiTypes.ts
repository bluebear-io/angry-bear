import type { DeepCamelCase } from '@api/utils/keys'

// Raw shapes mirror the Go DTOs in internal/console (snake_case). Each is
// declared once; the app type is derived with DeepCamelCase.

export type ApiResponse<T> = { data: T }

export type RuleDestination = 'repo' | 'machine'
// Which file a settings save writes: none when the selection has several
// projects, or one project without a remote.
export type EditableLevel = 'global' | 'project' | 'none'
export type TimeRange = '24h' | '7d'
export type AngerLevel = 'calm' | 'grumpy' | 'angry' | 'furious'

type RawDetectedProject = {
  key: string
  name: string
  roots: string[]
  last_hook_at: string
  // Keyed by agent name: the last hook each agent sent from this project.
  agents: Record<string, string>
  skill_count: number
  skipped: boolean
}

// last_hook_at is Go's zero time when the agent never sent a hook.
type RawAgentHealth = {
  agent: string
  installed: boolean
  live: boolean
  last_hook_at: string
}

// project: the project key, or 'global' for a user-level skill.
// checks: the file patterns the skill checks in the group's project.
type RawSkill = {
  name: string
  description: string
  project: string
  checks: string[]
  loaded_by: string[]
}

// A skill file without its frontmatter, as the project's skill scan found it.
type RawSkillContent = { name: string; description: string; project: string; markdown: string }

type RawSkillGroup = { project: string; name: string; skills: RawSkill[] }

type RawRuleFields = {
  tool: string
  path: string
  command?: string
  skill: string
  agent: string
}

// The server reports where each rule lives; a value outside RuleDestination is
// a server bug the UI shows rather than guesses around.
type RawRule = RawRuleFields & { index: number; source: RuleDestination }

type RawRuleGroup = { project: string; rules: RawRule[] }

type RawEvent = {
  at?: string
  time: string
  action: string
  project: string
  // The detected project key the event's project name resolves to.
  key: string
  session: string
  agent: string
  tool: string
  skill: string
  path: string
  is_block: boolean
  is_load: boolean
  is_expire: boolean
}

type RawJudgeConfig = {
  enabled?: boolean
  checker_model?: string
  parent_model?: string
  checker_effort?: string
  parent_effort?: string
  max_checkers?: number
  max_usd?: number
  concurrency?: number
  merge_under_lines?: number
  max_diff_bytes?: number
  timeout_minutes?: number
  severity_policy?: string
  state_dir?: string
  skill_map?: { path: string; skill: string }[]
  skill_dirs?: string[]
  ignore_skills?: string[]
  plan_paths?: string[]
  plan_skills?: string[]
  require_plan?: boolean
  claude_bin?: string
}

type RawSettings = {
  skill_paths: string[]
  state_ttl_hours: number
  skill_ttl_minutes: number
  default_agent: string
  ignore_patterns: string[]
  judge?: RawJudgeConfig
}

// A model the judge may run: its claude CLI id and display name.
type RawJudgeModel = { id: string; name: string }

type RawSettingsResponse = {
  settings: RawSettings
  editable_level: EditableLevel
  // The only values the judge's model and effort settings accept, and the
  // judge's defaults for an unset one.
  judge_models: RawJudgeModel[]
  judge_efforts: string[]
  judge_defaults: { checker_model: string; parent_model: string; effort: string }
}

type RawChecker = {
  skill: string
  aspect: { skill: string; name: string; text: string }
  files: { path: string; skills: string[] | null }[]
  plans?: string[]
  diff_file?: string
  delta_file?: string
  // The run's own copy of the patch, in its run dir; absent in older runs.
  patch?: string
}

type RawRunMeta = {
  id: string
  top: string
  branch: string
  session: string
  started: string
  checkers: RawChecker[] | null
  // Absent in runs recorded before the judge recorded its models.
  checker_model?: string
  parent_model?: string
  checker_effort?: string
  parent_effort?: string
  // The picked context files the root judge did not find in the checkout.
  context_missing?: string[]
  // No files are mapped to skills: no checker ran, the parent judged the push
  // against the instruction files alone. Absent in runs recorded before it.
  root_only?: boolean
  // The generated, lock and vendored files a root-only run did not judge.
  skipped_files?: string[]
  // Set on a push let through with the override push option: no checker ran.
  override?: { command: string; violations: number }
}

type RawViolation = {
  file: string
  line?: number
  skill: string
  rule: string
  why: string
  evidence?: string
  severity?: string
  question?: string
  aspect?: string
}

export type RunEventType =
  | 'checker_started'
  | 'tool_use'
  | 'text'
  | 'finding'
  | 'checker_done'
  | 'parent_started'
  | 'verdict'

type RawRunEvent = {
  type: RunEventType
  at: string
  checker?: string
  // Index into the run's checkers; set on every checker event, never on the
  // parent judge's. Aspect names can repeat, so this identifies a checker.
  checker_index?: number
  tool?: string
  path?: string
  text?: string
  file?: string
  line?: number
  severity?: string
  summary?: string
  cost?: number
  seconds?: number
  failed?: boolean
  reason?: string
  verdict?: {
    verdict: 'pass' | 'fail' | 'error'
    violations: RawViolation[] | null
    message?: string
    seconds?: number
  }
}

// Computed by the console from the judge's own rules: refused means the
// judge's Decide found a blocking violation.
type RawRunSummary = {
  status: 'running' | 'pass' | 'fail' | 'error' | 'overridden'
  refused: boolean
  blocking: number
  warnings: number
  // Indexes of the verdict's violations that refuse the push.
  refusing?: number[]
  // What the checkers have spent while the run goes; once it has a verdict,
  // the run's total, parent judge included.
  total_cost: number
  duration_seconds?: number
  message?: string
  // How many violations of an open refusal an overridden push let through.
  overridden?: number
}

type RawRunListItem = RawRunMeta & { project: string; summary: RawRunSummary }

type RawRun = {
  meta: RawRunMeta
  events: RawRunEvent[]
  summary: RawRunSummary
  // The key and display name of the project the run's checkout belongs to.
  project: string
  project_name: string
  // Names the run's model ids; a recorded id not in it shows as is.
  judge_models: RawJudgeModel[]
}

type RawReviewComment = {
  line?: number
  severity?: string
  // Whether the finding refuses the push.
  blocks: boolean
  // A checker's own finding line has only its summary, sent as the rule.
  rule: string
  why?: string
  evidence?: string
  // A checker's finding the parent judge left out of its verdict.
  dropped?: boolean
}

type RawReviewLine = {
  kind: 'context' | 'added' | 'removed'
  // Line numbers in the old and the new file; absent where the line has none.
  old?: number
  new?: number
  text: string
  comments?: RawReviewComment[]
}

type RawReviewFile = {
  path: string
  old_path?: string
  change?: 'modified' | 'added' | 'deleted' | 'renamed'
  status: 'fail' | 'warn' | 'pass'
  // Its findings, less those the parent judge dropped.
  findings: number
  dropped: number
  // The distinct rules its kept findings name.
  rules: string[]
  // Findings with no line, or a line outside the diff.
  comments: RawReviewComment[]
  hunks: { header: string; lines: RawReviewLine[] }[]
}

// One checker of a run, file by file: what it was given and what it found.
type RawCheckerReview = {
  index: number
  skill: string
  aspect: string
  // The aspect text the checker judged against, as the run recorded it.
  rule: string
  // False for runs recorded before the judge kept each checker's patch.
  diff_kept: boolean
  files: RawReviewFile[]
}

type RawAnger = {
  score: number
  level: AngerLevel
  next: number
  last_violation_at?: string
  last_pass_at?: string
}

// One level of a project's file tree: folders first, then files.
type RawProjectTree = { dir: string; entries: { name: string; path: string; dir: boolean }[] }

// The root judge's context files. present: a regular file in the checkout now.
type RawContextFile = { path: string; present: boolean }
type RawProjectContext = { always: RawContextFile[]; picked: RawContextFile[] }

// A check: the files a skill checks, and which rules file holds it.
type RawCheck = { pattern: string; destination: RuleDestination }
// global: the skill lies outside the project, at user level.
type RawCheckSkill = { name: string; description: string; global: boolean; checks: RawCheck[] }
// machine_reason: why checks cannot be saved on this machine (no git remote).
type RawProjectChecks = {
  machine_available: boolean
  machine_reason?: string
  skills: RawCheckSkill[]
}

export type DetectedProject = DeepCamelCase<Omit<RawDetectedProject, 'agents'>> & {
  agents: RawDetectedProject['agents']
}
export type AgentHealth = DeepCamelCase<RawAgentHealth>
export type Skill = DeepCamelCase<RawSkill>
export type SkillGroup = DeepCamelCase<RawSkillGroup>
export type SkillContent = DeepCamelCase<RawSkillContent>
export type Rule = DeepCamelCase<RawRule>
export type RuleGroup = DeepCamelCase<RawRuleGroup>
export type RuleFields = DeepCamelCase<RawRuleFields>
export type AngerEvent = DeepCamelCase<RawEvent>
export type Settings = DeepCamelCase<RawSettings>
export type SettingsResponse = DeepCamelCase<RawSettingsResponse>
export type JudgeModel = DeepCamelCase<RawJudgeModel>
export type RunMeta = DeepCamelCase<RawRunMeta>
export type RunEvent = DeepCamelCase<RawRunEvent>
export type RunSummary = DeepCamelCase<RawRunSummary>
export type RunListItem = DeepCamelCase<RawRunListItem>
export type Run = DeepCamelCase<RawRun>
export type Anger = DeepCamelCase<RawAnger>
export type CheckerReview = DeepCamelCase<RawCheckerReview>
export type ReviewFile = DeepCamelCase<RawReviewFile>
export type ReviewComment = DeepCamelCase<RawReviewComment>
export type ReviewLine = DeepCamelCase<RawReviewLine>
export type ProjectTree = DeepCamelCase<RawProjectTree>
export type TreeEntry = ProjectTree['entries'][number]
export type ProjectContext = DeepCamelCase<RawProjectContext>
export type ContextFile = DeepCamelCase<RawContextFile>
export type Check = DeepCamelCase<RawCheck>
export type CheckSkill = DeepCamelCase<RawCheckSkill>
export type ProjectChecks = DeepCamelCase<RawProjectChecks>
// project is the key of a project whose skill scan lists the skill.
export type SkillContentArg = { name: string; project: string }
export type CheckerReviewArg = { runId: string; index: number }

// An empty list selects everything.
export type FilterArg = { projects: string[]; agents: string[]; range: TimeRange }
export type ProjectsArg = Pick<FilterArg, 'projects'>

// projects and anger only say what changed; the client refetches.
export type StreamMessages = {
  snapshot: { runsDirReady: boolean }
  projects: Record<string, never>
  event: AngerEvent
  run: RunListItem
  run_event: { runId: string; event: RunEvent }
  anger: Record<string, never>
}

export type StreamMessageName = keyof StreamMessages

export type SetProjectSkippedArg = { key: string; skipped: boolean }
export type AddRuleArg = { project: string; rule: RuleFields; destination: RuleDestination }
export type UpdateRuleArg = AddRuleArg & { index: number }
export type DeleteRuleArg = { project: string; index: number; destination: RuleDestination }
export type UpdateSettingsArg = ProjectsArg & { settings: Settings }
export type ProjectTreeArg = { key: string; dir: string }
export type SetProjectContextArg = { key: string; picked: string[] }
// replace names the existing check of the same skill that this one replaces.
export type SaveCheckArg = { key: string; skill: string } & Check & { replace?: Check }
export type DeleteCheckArg = { key: string; skill: string } & Check
