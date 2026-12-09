import type { ReactNode } from 'react'
import { FixtureRouter } from '@test/fixtureRouter'
import { SkillDetailView } from './SkillDetailView'
import type { SkillDetailViewProps } from './SkillDetailView'
import type { ProjectRule } from '../types'

const inAngryBear = { project: 'github.com/bluebear-io/angry-bear', projectName: 'angry-bear' }

const rules: ProjectRule[] = [
  {
    ...inAngryBear,
    index: 0,
    tool: 'Edit',
    path: '**/*.go',
    skill: 'go',
    agent: '*',
    source: 'repo',
  },
  {
    ...inAngryBear,
    index: 1,
    tool: 'Bash',
    path: '**',
    command: 'git',
    skill: 'go',
    agent: 'claude',
    source: 'machine',
  },
]

const props: SkillDetailViewProps = {
  name: 'go',
  detail: {
    kind: 'ready',
    data: {
      skill: {
        name: 'go',
        description: 'Go coding standards.',
        source: '/work/repo/.claude/skills/go',
        agent: 'claude',
        loadedBy: ['claude'],
      },
      rules,
    },
  },
  editor: { mode: 'closed' },
  agentOptions: ['*', 'claude', 'cursor'],
  projectOptions: [
    { value: 'github.com/bluebear-io/angry-bear', label: 'angry-bear' },
    { value: 'github.com/bluebear-io/handler', label: 'handler' },
  ],
  showProject: false,
  canSubmit: true,
  submitting: false,
  formError: undefined,
  deletion: null,
  deleteError: undefined,
  onAdd: () => {},
  onEdit: () => {},
  onDraftChange: () => {},
  onSubmit: () => {},
  onEditorCancel: () => {},
  onDelete: () => {},
  onDeleteConfirm: () => {},
  onDeleteCancel: () => {},
}

const draft = {
  project: 'github.com/bluebear-io/angry-bear',
  tool: 'Edit',
  path: '**',
  command: '',
  agent: '*',
  destination: 'machine',
} as const

const skill = {
  name: 'go',
  description: 'Go coding standards.',
  source: '/work/repo/.claude/skills/go',
  agent: 'claude',
  loadedBy: ['claude'],
}

const inRouter = (view: ReactNode) => <FixtureRouter path="/skills/go">{view}</FixtureRouter>

export default {
  Ready: inRouter(<SkillDetailView {...props} />),
  SeveralProjects: inRouter(
    <SkillDetailView
      {...props}
      showProject
      detail={{
        kind: 'ready',
        data: {
          skill,
          rules: [
            ...rules,
            { ...rules[0], project: 'github.com/bluebear-io/handler', projectName: 'handler' },
          ],
        },
      }}
    />
  ),
  Adding: inRouter(<SkillDetailView {...props} editor={{ mode: 'add', draft }} />),
  Editing: inRouter(<SkillDetailView {...props} editor={{ mode: 'edit', index: 0, draft }} />),
  ConfirmingDelete: inRouter(<SkillDetailView {...props} deletion={rules[0]} />),
  NoRules: inRouter(
    <SkillDetailView
      {...props}
      detail={{
        kind: 'ready',
        data: { skill, rules: [] },
      }}
    />
  ),
  NotFound: inRouter(<SkillDetailView {...props} detail={{ kind: 'ready', data: null }} />),
  Loading: inRouter(<SkillDetailView {...props} detail={{ kind: 'loading' }} />),
  Error: inRouter(
    <SkillDetailView {...props} detail={{ kind: 'error', message: 'Request failed (500)' }} />
  ),
}
