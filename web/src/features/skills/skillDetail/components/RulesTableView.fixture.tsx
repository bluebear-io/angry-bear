import { RulesTableView } from './RulesTableView'
import type { Rule, RuleDestination } from '@api/apiTypes'
import type { ProjectRule } from '../../types'

const inAngryBear = (rule: Rule): ProjectRule => ({
  ...rule,
  project: 'github.com/bluebear-io/angry-bear',
  projectName: 'angry-bear',
})

const ruleFields: Rule[] = [
  { index: 0, tool: 'Edit', path: '**/*.go', skill: 'go', agent: '*', source: 'repo' },
  {
    index: 1,
    tool: 'Bash',
    path: '**',
    command: 'git',
    skill: 'go',
    agent: 'claude',
    source: 'machine',
  },
  {
    index: 2,
    tool: 'Write',
    path: 'services/deeply-nested-directory/another-nested-directory/generated/very_long_component_name.test.tsx',
    skill: 'go',
    agent: 'cursor',
    source: 'repo',
  },
]

const rules = ruleFields.map(inAngryBear)

// A source the server should never send.
const serverSource: string = 'elsewhere'

export default {
  Default: (
    <RulesTableView rules={rules} showProject={false} onEdit={() => {}} onDelete={() => {}} />
  ),
  SeveralProjects: (
    <RulesTableView
      rules={[
        ...rules,
        { ...rules[0], project: 'github.com/bluebear-io/handler', projectName: 'handler' },
      ]}
      showProject
      onEdit={() => {}}
      onDelete={() => {}}
    />
  ),
  UnknownSource: (
    <RulesTableView
      rules={[...rules, { ...rules[0], index: 3, source: serverSource as RuleDestination }]}
      showProject={false}
      onEdit={() => {}}
      onDelete={() => {}}
    />
  ),
}
