import type { ReactNode } from 'react'
import { FixtureRouter } from '@test/fixtureRouter'
import { SkillsView } from './SkillsView'
import type { SkillRow } from './types'

const rows: SkillRow[] = [
  {
    key: 'github.com/bluebear-io/angry-bear/go-coding-standards',
    name: 'go-coding-standards',
    description: 'Go coding standards for BlueDen repositories.',
    project: 'github.com/bluebear-io/angry-bear',
    projectLabel: 'angry-bear',
    checks: ['**/*.go', 'go.mod'],
    loadedBy: ['claude'],
  },
  {
    key: 'global/a-skill-with-an-extremely-long-name-that-has-to-be-clipped-to-fit',
    name: 'a-skill-with-an-extremely-long-name-that-has-to-be-clipped-to-fit',
    description: 'A user-level skill every project lists.',
    project: 'github.com/bluebear-io/angry-bear',
    projectLabel: 'global',
    checks: [],
    loadedBy: [],
  },
  {
    key: 'github.com/bluebear-io/handler/handler-standards',
    name: 'handler-standards',
    description: 'Handler rules.',
    project: 'github.com/bluebear-io/handler',
    projectLabel: 'handler',
    checks: ['handler/**'],
    loadedBy: ['claude', 'cursor'],
  },
]

const inRouter = (view: ReactNode) => <FixtureRouter path="/skills">{view}</FixtureRouter>

export default {
  Ready: inRouter(<SkillsView rows={{ kind: 'ready', data: rows }} onOpen={() => {}} />),
  Empty: inRouter(<SkillsView rows={{ kind: 'ready', data: [] }} onOpen={() => {}} />),
  Loading: inRouter(<SkillsView rows={{ kind: 'loading' }} onOpen={() => {}} />),
  Error: inRouter(
    <SkillsView rows={{ kind: 'error', message: 'Request failed (500)' }} onOpen={() => {}} />
  ),
}
