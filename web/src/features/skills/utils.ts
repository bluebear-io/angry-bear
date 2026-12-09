import { ALL_AGENTS } from './consts'
import type {
  AddRuleArg,
  DetectedProject,
  Rule,
  RuleDestination,
  RuleGroup,
  SkillGroup,
} from '@api/apiTypes'
import type { ProjectRule, RuleDraft, SkillRow, SkillScope, SkillSection } from './types'

export const scopeOf = (source: string, projectRoots: string[]): SkillScope =>
  projectRoots.some((root) => source === root || source.startsWith(`${root}/`))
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

// One section per project, in the server's order; within it, project skills
// first, like the terminal's PROJECT and GLOBAL sections.
export const buildSkillSections = (
  groups: SkillGroup[],
  ruleGroups: RuleGroup[],
  projects: DetectedProject[]
): SkillSection[] =>
  groups.map((group) => {
    const roots = projects.find((project) => project.key === group.project)?.roots ?? []
    const rules = ruleGroups.find((ruleGroup) => ruleGroup.project === group.project)?.rules ?? []
    const rows = group.skills
      .map((skill): SkillRow => {
        const own = rules.filter((rule) => rule.skill === skill.name)
        return {
          project: group.project,
          name: skill.name,
          description: skill.description,
          scope: scopeOf(skill.source, roots),
          agent: skill.agent,
          ruleCount: own.length,
          hasRepoRule: own.some((rule) => destinationOf(rule) === 'repo'),
          loadedBy: skill.loadedBy,
        }
      })
      .sort((a, b) => (a.scope === b.scope ? 0 : a.scope === 'project' ? -1 : 1))
    return { project: group.project, name: group.name, rows }
  })

// The skill's rules in every listed project, each tagged with its project.
export const skillRules = (
  ruleGroups: RuleGroup[],
  skillGroups: SkillGroup[],
  skill: string
): ProjectRule[] =>
  ruleGroups.flatMap((ruleGroup) => {
    const projectName =
      skillGroups.find((group) => group.project === ruleGroup.project)?.name ?? ruleGroup.project
    return ruleGroup.rules
      .filter((rule) => rule.skill === skill)
      .map((rule) => ({ ...rule, project: ruleGroup.project, projectName }))
  })

export const newDraft = (project: string, defaultAgent: string): RuleDraft => ({
  project,
  tool: 'Edit',
  path: '**',
  command: '',
  agent: defaultAgent || ALL_AGENTS,
  destination: 'machine',
})

export const draftFromRule = (rule: ProjectRule, destination: RuleDestination): RuleDraft => ({
  project: rule.project,
  tool: rule.tool,
  path: rule.path,
  command: rule.command ?? '',
  agent: rule.agent,
  destination,
})

export const isDraftValid = (draft: RuleDraft): boolean =>
  draft.project !== '' && draft.path.trim() !== ''

export const ruleArgFromDraft = (skill: string, draft: RuleDraft): AddRuleArg => {
  const command = draft.command.trim()
  return {
    project: draft.project,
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
