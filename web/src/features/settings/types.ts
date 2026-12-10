import type { JudgeModel } from '@api/apiTypes'

// Judge text fields hold '' for a value left to its default.
export type JudgeDraft = {
  enabled: boolean
  requirePlan: boolean
  checkerModel: string
  checkerEffort: string
  parentModel: string
  parentEffort: string
  maxCheckers: string
  maxUsd: string
  concurrency: string
  timeoutMinutes: string
  maxDiffBytes: string
  mergeUnderLines: string
  claudeBin: string
  stateDir: string
  skillDirs: string
  ignoreSkills: string
  planPaths: string
  planSkills: string
}

export type SettingsDraft = {
  skillTtlMinutes: string
  stateTtlHours: string
  defaultAgent: string
  judge: JudgeDraft
}

export type JudgeNumberField =
  | 'maxCheckers'
  | 'concurrency'
  | 'timeoutMinutes'
  | 'maxDiffBytes'
  | 'mergeUnderLines'
  | 'maxUsd'

export type JudgeTextField = 'claudeBin' | 'stateDir'

export type JudgeListField = 'skillDirs' | 'ignoreSkills' | 'planPaths' | 'planSkills'

export type JudgeSession = 'checker' | 'parent'

// The values the judge's model and effort settings accept, from the server.
export type JudgeChoices = {
  models: JudgeModel[]
  efforts: string[]
  defaults: { checkerModel: string; parentModel: string; effort: string }
}
