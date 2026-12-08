import type { Rule, RuleDestination, Skill } from '@api/apiTypes'

export type SkillScope = 'project' | 'global'

export type SkillRow = {
  name: string
  description: string
  scope: SkillScope
  agent: string
  ruleCount: number
  hasRepoRule: boolean
  loadedBy: string[]
}

export type SkillDetail = { skill: Skill; rules: Rule[] }

export type RuleDraft = {
  tool: string
  path: string
  command: string
  agent: string
  destination: RuleDestination
}

export type RuleEditorState =
  | { mode: 'closed' }
  | { mode: 'add'; draft: RuleDraft }
  | { mode: 'edit'; index: number; draft: RuleDraft }
