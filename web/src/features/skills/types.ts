import type { Rule, RuleDestination, Skill } from '@api/apiTypes'

export type SkillScope = 'project' | 'global'

export type SkillRow = {
  // The detected project key the skill was listed for.
  project: string
  name: string
  description: string
  scope: SkillScope
  agent: string
  ruleCount: number
  hasRepoRule: boolean
  loadedBy: string[]
}

// One project's skills, as the Skills page groups them.
export type SkillSection = { project: string; name: string; rows: SkillRow[] }

// A rule with the project whose config holds it.
export type ProjectRule = Rule & { project: string; projectName: string }

export type SkillDetail = { skill: Skill; rules: ProjectRule[] }

export type RuleDraft = {
  // The project key the rule is saved for.
  project: string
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
