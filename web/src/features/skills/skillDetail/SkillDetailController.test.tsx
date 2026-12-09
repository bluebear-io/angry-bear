import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { Provider } from 'react-redux'
import { describe, expect, it } from 'vitest'
import { makeStore } from '@store/store'
import { FixtureRouter } from '@test/fixtureRouter'
import { rawProject, rawSettings } from '@test/payloads'
import { server } from '@test/server'
import { SkillDetailController } from './SkillDetailController'

const goSkill = {
  name: 'go',
  description: 'Go standards',
  source: '/home/.claude/skills/go',
  agent: 'claude',
  loaded_by: [],
}

const goRule = {
  index: 0,
  tool: 'Edit',
  path: '**/*.go',
  skill: 'go',
  agent: '*',
  source: 'machine',
}

// Two projects in view, each with rule 0 for the go skill.
const serveTwoProjects = () =>
  server.use(
    http.get('/api/projects', () =>
      HttpResponse.json({ data: [rawProject('k1', 'acme'), rawProject('k2', 'tools')] })
    ),
    http.get('/api/agents', () => HttpResponse.json({ data: [] })),
    http.get('/api/settings', () =>
      HttpResponse.json({ data: { settings: rawSettings(), editable_level: 'none' } })
    ),
    http.get('/api/skills', () =>
      HttpResponse.json({
        data: [
          { project: 'k1', name: 'acme', skills: [goSkill] },
          { project: 'k2', name: 'tools', skills: [goSkill] },
        ],
      })
    ),
    http.get('/api/rules', () =>
      HttpResponse.json({
        data: [
          { project: 'k1', rules: [goRule] },
          { project: 'k2', rules: [goRule] },
        ],
      })
    )
  )

const renderDetail = () =>
  render(
    <Provider store={makeStore()}>
      <FixtureRouter path="/skills/go">
        <SkillDetailController name="go" project={undefined} />
      </FixtureRouter>
    </Provider>
  )

describe('SkillDetailController', () => {
  it('saves an edited rule to its own project when several are in view', async () => {
    serveTwoProjects()
    const sent: string[] = []
    server.use(
      http.put('/api/rules/:index', ({ request }) => {
        sent.push(new URL(request.url).searchParams.getAll('project').join(','))
        return HttpResponse.json({ data: { project: 'k2', rules: [goRule] } })
      })
    )
    renderDetail()

    fireEvent.click(await screen.findByRole('button', { name: 'Edit rule 0 in tools' }))
    fireEvent.click(screen.getByRole('button', { name: 'Save rule' }))

    await waitFor(() => expect(sent).toEqual(['k2']))
  })

  it('deletes a rule from its own project when several are in view', async () => {
    serveTwoProjects()
    const sent: string[] = []
    server.use(
      http.delete('/api/rules/:index', ({ request }) => {
        sent.push(new URL(request.url).searchParams.getAll('project').join(','))
        return HttpResponse.json({ data: { project: 'k2', rules: [] } })
      })
    )
    renderDetail()

    fireEvent.click(await screen.findByRole('button', { name: 'Delete rule 0 in tools' }))
    fireEvent.click(screen.getByRole('button', { name: 'Delete rule' }))

    await waitFor(() => expect(sent).toEqual(['k2']))
  })

  it('adds the rule to the project picked in the form', async () => {
    let posted: unknown
    server.use(
      http.get('/api/projects', () =>
        HttpResponse.json({
          data: [
            rawProject('k1', 'acme'),
            rawProject('k2', 'tools'),
            rawProject('k3', 'old', true),
          ],
        })
      ),
      http.get('/api/agents', () => HttpResponse.json({ data: [] })),
      http.get('/api/settings', () =>
        HttpResponse.json({ data: { settings: rawSettings(), editable_level: 'global' } })
      ),
      http.get('/api/skills', () =>
        HttpResponse.json({
          data: [
            { project: 'k1', name: 'acme', skills: [goSkill] },
            { project: 'k2', name: 'tools', skills: [goSkill] },
          ],
        })
      ),
      http.get('/api/rules', () =>
        HttpResponse.json({
          data: [
            { project: 'k1', rules: [] },
            { project: 'k2', rules: [] },
          ],
        })
      ),
      http.post('/api/rules', async ({ request }) => {
        posted = await request.json()
        return HttpResponse.json({ data: { project: 'k2', rules: [] } })
      })
    )
    render(
      <Provider store={makeStore()}>
        <FixtureRouter path="/skills/go">
          <SkillDetailController name="go" project="k1" />
        </FixtureRouter>
      </Provider>
    )

    fireEvent.click(await screen.findByRole('button', { name: 'Add rule' }))
    const picker = screen.getByRole('combobox', { name: 'Project' })
    expect(picker).toHaveTextContent('acme')
    fireEvent.click(picker)
    expect(screen.queryByRole('option', { name: 'old' })).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('option', { name: 'tools' }))
    fireEvent.click(screen.getAllByRole('button', { name: 'Add rule' }).at(-1) as HTMLElement)

    await waitFor(() =>
      expect(posted).toEqual({
        project: 'k2',
        destination: 'machine',
        rule: { tool: 'Edit', path: '**', skill: 'go', agent: '*' },
      })
    )
  })
})
