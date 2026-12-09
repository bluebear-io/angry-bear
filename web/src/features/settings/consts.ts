import type { JudgeListField, JudgeNumberField, JudgeSession, JudgeTextField } from './types'

// Field descriptions mirror internal/tui/settings.go.
export const SETTING_DESCRIPTIONS = {
  skillTtlMinutes: 'How long a loaded skill stays valid. 0 = no expiry.',
  stateTtlHours: 'How long session state files are kept before pruning.',
  defaultAgent: 'Default agent scope for new rules: claude, cursor, or * (all).',
} as const

// Defaults and allowed efforts mirror internal/judge/settings.go and
// engine.JudgeEfforts.
export const DEFAULT_JUDGE_MODEL = 'claude-opus-5-5'
export const DEFAULT_JUDGE_EFFORT = 'medium'
export const JUDGE_EFFORTS = ['low', 'medium', 'high', 'xhigh', 'max'] as const
export const MODEL_ALIASES = ['opus', 'sonnet', 'haiku'] as const
// Radix Select has no empty value: this option stands for "no value set".
export const DEFAULT_OPTION = 'default'

export const JUDGE_SESSIONS: { session: JudgeSession; label: string; description: string }[] = [
  {
    session: 'checker',
    label: 'Checker',
    description: 'Each checker reviews the push against one skill.',
  },
  {
    session: 'parent',
    label: 'Parent',
    description: 'The parent judge weighs the checkers’ findings and gives the verdict.',
  },
]

export const JUDGE_NUMBER_FIELDS: {
  field: JudgeNumberField
  label: string
  placeholder: string
  description: string
}[] = [
  {
    field: 'maxCheckers',
    label: 'Max checkers',
    placeholder: '12',
    description: 'The most checkers one push may plan.',
  },
  {
    field: 'maxUsd',
    label: 'Max cost (USD)',
    placeholder: 'no cap',
    description: 'The most one push may be estimated to cost.',
  },
  {
    field: 'concurrency',
    label: 'Concurrency',
    placeholder: '6',
    description: 'How many checkers run at once.',
  },
  {
    field: 'timeoutMinutes',
    label: 'Timeout (minutes)',
    placeholder: '15',
    description: 'How long one session may run.',
  },
  {
    field: 'maxDiffBytes',
    label: 'Max diff bytes',
    placeholder: '1500000',
    description: 'The most diff one checker reads.',
  },
  {
    field: 'mergeUnderLines',
    label: 'Merge under lines',
    placeholder: 'no limit',
    description: 'A skill whose files change at most this many lines is one checker.',
  },
]

export const JUDGE_TEXT_FIELDS: {
  field: JudgeTextField
  label: string
  placeholder: string
  description: string
}[] = [
  {
    field: 'claudeBin',
    label: 'Claude CLI',
    placeholder: 'claude',
    description: 'The claude CLI the judge runs.',
  },
  {
    field: 'stateDir',
    label: 'State directory',
    placeholder: '~/.angry-bear/judge',
    description: 'Where the judge keeps its runs and log.',
  },
]

export const JUDGE_LIST_FIELDS: {
  field: JudgeListField
  label: string
  placeholder: string
  description: string
}[] = [
  {
    field: 'skillDirs',
    label: 'Skill directories',
    placeholder: 'skill paths and ~/.claude/skills',
    description: 'Where SKILL.md files are looked up. Separate entries with commas.',
  },
  {
    field: 'ignoreSkills',
    label: 'Ignored skills',
    placeholder: 'none',
    description: 'Skills never judged. Separate entries with commas.',
  },
  {
    field: 'planPaths',
    label: 'Plan paths',
    placeholder: 'none',
    description: 'Globs of plan and spec files. Separate entries with commas.',
  },
  {
    field: 'planSkills',
    label: 'Plan skills',
    placeholder: 'none',
    description: 'Skills that judge every plan file. Separate entries with commas.',
  },
]
