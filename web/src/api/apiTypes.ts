import type { DeepCamelCase } from '@api/utils/keys'

// Raw shapes mirror the Go DTOs in internal/console (snake_case). Each is
// declared once; the app type is derived with DeepCamelCase.

export type ApiResponse<T> = { data: T }

export type RuleDestination = 'repo' | 'machine'
export type SettingsLevel = 'global' | 'project'
export type AngerLevel = 'calm' | 'grumpy' | 'angry' | 'furious'

type RawProject = {
  root: string
  name: string
  config_path: string
  repo_config_dir: string
  state_dir: string
  paths: string[]
}

type RawKnownProject = {
  name: string
  path: string
  repo_slug: string
  local_paths: string[]
  agents: string[]
}

type RawProjects = { current: RawProject; projects: RawKnownProject[] }

type RawSkill = {
  name: string
  description: string
  source: string
  agent: string
  loaded_by: string[]
}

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

type RawEvent = {
  at?: string
  time: string
  action: string
  project: string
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

type RawChecker = {
  skill: string
  aspect: { skill: string; name: string; text: string }
  files: { path: string; skills: string[] | null }[]
  plans?: string[]
  diff_file?: string
  delta_file?: string
}

type RawRunMeta = {
  id: string
  top: string
  branch: string
  session: string
  started: string
  checkers: RawChecker[] | null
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
  status: 'running' | 'pass' | 'fail' | 'error'
  refused: boolean
  blocking: number
  warnings: number
  // What the checkers have spent while the run goes; once it has a verdict,
  // the run's total, parent judge included.
  total_cost: number
  duration_seconds?: number
  message?: string
}

type RawRunListItem = RawRunMeta & { summary: RawRunSummary }

type RawRun = { meta: RawRunMeta; events: RawRunEvent[]; summary: RawRunSummary }

type RawAnger = {
  // The project the anger was computed for, so a project switch is not read as new activity.
  project_root: string
  score: number
  level: AngerLevel
  next: number
  last_violation_at?: string
  last_pass_at?: string
}

export type Projects = DeepCamelCase<RawProjects>
export type ProjectInfo = DeepCamelCase<RawProject>
export type Skill = DeepCamelCase<RawSkill>
export type Rule = DeepCamelCase<RawRule>
export type RuleFields = DeepCamelCase<RawRuleFields>
export type AngerEvent = DeepCamelCase<RawEvent>
export type Settings = DeepCamelCase<RawSettings>
export type RunMeta = DeepCamelCase<RawRunMeta>
export type RunEvent = DeepCamelCase<RawRunEvent>
export type RunSummary = DeepCamelCase<RawRunSummary>
export type RunListItem = DeepCamelCase<RawRunListItem>
export type Run = DeepCamelCase<RawRun>
export type Anger = DeepCamelCase<RawAnger>
export type HookHealth = Record<string, boolean>

export type StreamMessages = {
  snapshot: { skills: Skill[]; events: AngerEvent[]; runs: RunListItem[]; anger: Anger }
  event: AngerEvent
  skills: Skill[]
  run: RunListItem
  run_event: { runId: string; event: RunEvent }
  anger: Anger
}

export type StreamMessageName = keyof StreamMessages

export type AddRuleArg = { rule: RuleFields; destination: RuleDestination }
export type UpdateRuleArg = AddRuleArg & { index: number }
export type DeleteRuleArg = { index: number; destination: RuleDestination }
export type UpdateSettingsArg = { settings: Settings; level: SettingsLevel }
