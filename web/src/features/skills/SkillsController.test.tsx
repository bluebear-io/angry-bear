import { render, screen, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { Provider } from 'react-redux'
import { describe, expect, it } from 'vitest'
import { makeStore } from '@store/store'
import { FixtureRouter } from '@test/fixtureRouter'
import { rawProject } from '@test/payloads'
import { server } from '@test/server'
import { SkillsController } from './SkillsController'

const rawSkill = (name: string, source: string) => ({
  name,
  description: `${name} standards`,
  source,
  agent: 'claude',
  loaded_by: [],
})

describe('SkillsController', () => {
  it('lists the skills of each project under that project', async () => {
    server.use(
      http.get('/api/projects', () =>
        HttpResponse.json({ data: [rawProject('k1', 'acme'), rawProject('k2', 'tools')] })
      ),
      http.get('/api/skills', () =>
        HttpResponse.json({
          data: [
            { project: 'k1', name: 'acme', skills: [rawSkill('go', '/work/acme/.claude/go')] },
            { project: 'k2', name: 'tools', skills: [rawSkill('ts', '/work/tools/.claude/ts')] },
          ],
        })
      ),
      http.get('/api/rules', () =>
        HttpResponse.json({
          data: [
            {
              project: 'k1',
              rules: [
                { index: 0, tool: 'Edit', path: '**', skill: 'go', agent: '*', source: 'repo' },
              ],
            },
            { project: 'k2', rules: [] },
          ],
        })
      )
    )
    render(
      <Provider store={makeStore()}>
        <FixtureRouter path="/skills">
          <SkillsController />
        </FixtureRouter>
      </Provider>
    )

    const acme = await screen.findByRole('region', { name: 'acme' })
    const tools = screen.getByRole('region', { name: 'tools' })
    expect(within(acme).getByRole('link', { name: 'go' })).toBeInTheDocument()
    expect(within(acme).queryByRole('link', { name: 'ts' })).not.toBeInTheDocument()
    expect(within(acme).getByRole('row', { name: /go/ })).toHaveTextContent('1 (repo)')
    expect(within(tools).getByRole('link', { name: 'ts' })).toBeInTheDocument()
  })
})
