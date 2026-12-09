import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { RulesTableView } from './RulesTableView'
import type { RuleDestination } from '@api/apiTypes'
import type { ProjectRule } from '../../types'

// A source the server should never send, to see that the table shows it.
const serverSource: string = 'elsewhere'

const inAcme = { project: 'k1', projectName: 'acme' }

const rules: ProjectRule[] = [
  { ...inAcme, index: 0, tool: 'Edit', path: '**/*.go', skill: 'go', agent: '*', source: 'repo' },
  {
    ...inAcme,
    index: 1,
    tool: 'Write',
    path: '**',
    skill: 'go',
    agent: '*',
    source: serverSource as RuleDestination,
  },
]

describe('rules table', () => {
  it('flags a rule with an unknown source and blocks editing or deleting it', () => {
    render(
      <RulesTableView rules={rules} showProject={false} onEdit={() => {}} onDelete={() => {}} />
    )

    expect(screen.getByText('unknown source')).toBeInTheDocument()
    expect(screen.queryByText('machine')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Edit rule 1' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Delete rule 1' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Edit rule 0' })).toBeEnabled()
  })
})
