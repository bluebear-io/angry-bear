import { ALL_AGENTS } from './consts'
import type { AddRuleArg, Rule, RuleDestination, Skill } from '@api/apiTypes'
import type { RuleDraft, SkillRow, SkillScope } from './types'

export const scopeOf = (source: string, projectRoot: string): SkillScope =>
  projectRoot !== '' && (source === projectRoot || source.startsWith(`${projectRoot}/`))
    ? 'project'
    : 'global'

// undefined when the server sent a source that is no destination: that rule
// cannot be edited or deleted, since either would write to a guessed file.
export const destinationOf = (rule: Rule): RuleDestination | undefined => {
  const source: string = rule.source
  switch (source) {
    case 'repo':
    case 'machine':
      return source
    default:
      return undefined
  }
}

// Project skills first, like the terminal's PROJECT and GLOBAL sections.
export const buildSkillRows = (skills: Skill[], rules: Rule[], projectRoot: string): SkillRow[] =>
  skills
    .map((skill): SkillRow => {
      const own = rules.filter((rule) => rule.skill === skill.name)
      return {
        name: skill.name,
        description: skill.description,
        scope: scopeOf(skill.source, projectRoot),
        agent: skill.agent,
        ruleCount: own.length,
        hasRepoRule: own.some((rule) => destinationOf(rule) === 'repo'),
        loadedBy: skill.loadedBy,
      }
    })
    .sort((a, b) => (a.scope === b.scope ? 0 : a.scope === 'project' ? -1 : 1))

export const newDraft = (defaultAgent: string): RuleDraft => ({
  tool: 'Edit',
  path: '**',
  command: '',
  agent: defaultAgent || ALL_AGENTS,
  destination: 'machine',
})

export const draftFromRule = (rule: Rule, destination: RuleDestination): RuleDraft => ({
  tool: rule.tool,
  path: rule.path,
  command: rule.command ?? '',
  agent: rule.agent,
  destination,
})

export const isDraftValid = (draft: RuleDraft): boolean => draft.path.trim() !== ''

export const ruleArgFromDraft = (skill: string, draft: RuleDraft): AddRuleArg => {
  const command = draft.command.trim()
  return {
    rule: {
      tool: draft.tool,
      path: draft.path.trim(),
      ...(command !== '' && { command }),
      skill,
      agent: draft.agent,
    },
    destination: draft.destination,
  }
}

// A rule may name an agent or tool that is no longer offered; keep it selectable.
export const withCurrent = (options: string[], current: string): string[] =>
  options.includes(current) ? options : [...options, current]
