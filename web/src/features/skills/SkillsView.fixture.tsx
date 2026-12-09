import type { ReactNode } from 'react'
import { FixtureRouter } from '@test/fixtureRouter'
import { SkillsView } from './SkillsView'
import type { SkillRow } from './types'

const rows: SkillRow[] = [
  {
    project: 'github.com/bluebear-io/angry-bear',
    name: 'go-coding-standards',
    description: 'Go coding standards for BlueDen repositories.',
    scope: 'project',
    agent: 'claude',
    ruleCount: 2,
    hasRepoRule: true,
    loadedBy: ['claude'],
  },
  {
    project: 'github.com/bluebear-io/angry-bear',
    name: 'a-skill-with-an-extremely-long-name-that-has-to-be-clipped-to-fit',
    description:
      'A description long enough that it must be clipped inside its flexible column instead of growing the row, so the table keeps a stable layout.',
    scope: 'global',
    agent: '*',
    ruleCount: 0,
    hasRepoRule: false,
    loadedBy: [],
  },
]

const inRouter = (view: ReactNode) => <FixtureRouter path="/skills">{view}</FixtureRouter>

export default {
  Ready: inRouter(<SkillsView skills={{ kind: 'ready', data: rows }} />),
  Empty: inRouter(<SkillsView skills={{ kind: 'ready', data: [] }} />),
  Loading: inRouter(<SkillsView skills={{ kind: 'loading' }} />),
  Error: inRouter(<SkillsView skills={{ kind: 'error', message: 'Request failed (500)' }} />),
}
