import { RulesTableView } from './RulesTableView'
import type { Rule, RuleDestination } from '@api/apiTypes'

const rules: Rule[] = [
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

// A source the server should never send.
const serverSource: string = 'elsewhere'

export default {
  Default: <RulesTableView rules={rules} onEdit={() => {}} onDelete={() => {}} />,
  UnknownSource: (
    <RulesTableView
      rules={[...rules, { ...rules[0], index: 3, source: serverSource as RuleDestination }]}
      onEdit={() => {}}
      onDelete={() => {}}
    />
  ),
}
