import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { Provider } from 'react-redux'
import { describe, expect, it } from 'vitest'
import { makeStore } from '@store/store'
import { FixtureRouter } from '@test/fixtureRouter'
import { rawProject } from '@test/payloads'
import { server } from '@test/server'
import { ProjectDetailController } from './ProjectDetailController'

const KEY = 'github.com/demo-org/judge-demo'
const ENCODED = encodeURIComponent(KEY)
const BASE = `/api/projects/${ENCODED}`

const checks = {
  machine_available: true,
  skills: [
    {
      name: 'errors-wrapped',
      description: 'Go error handling rules',
      global: false,
      checks: [{ pattern: '**/*.go', destination: 'repo' }],
    },
    { name: 'house-style', description: 'Shared style', global: true, checks: [] },
  ],
}

const context = {
  always: [
    { path: 'AGENTS.md', present: true },
    { path: 'CLAUDE.md', present: false },
  ],
  picked: [{ path: 'docs/architecture.md', present: false }],
}

const tree: Record<string, { name: string; path: string; dir: boolean }[]> = {
  '': [
    { name: 'docs', path: 'docs', dir: true },
    { name: 'internal', path: 'internal', dir: true },
    { name: 'main.go', path: 'main.go', dir: false },
  ],
  docs: [
    { name: 'architecture.md', path: 'docs/architecture.md', dir: false },
    { name: 'style.md', path: 'docs/style.md', dir: false },
  ],
}

// Requests reach the handlers only with the key in one escaped path segment.
const serveProject = () =>
  server.use(
    http.get('/api/projects', () =>
      HttpResponse.json({ data: [rawProject(KEY, 'demo-org/judge-demo')] })
    ),
    http.get(`${BASE}/checks`, () => HttpResponse.json(checks)),
    http.get(`${BASE}/context`, () => HttpResponse.json(context)),
    http.get(`${BASE}/tree`, ({ request }) => {
      const dir = new URL(request.url).searchParams.get('dir') ?? ''
      return HttpResponse.json({ dir, entries: tree[dir] ?? [] })
    })
  )

const renderPage = () =>
  render(
    <Provider store={makeStore()}>
      <FixtureRouter path={`/projects/${ENCODED}`}>
        <ProjectDetailController projectKey={KEY} />
      </FixtureRouter>
    </Provider>
  )

const pickSkill = (name: string) => {
  fireEvent.click(screen.getByRole('combobox', { name: 'Skill' }))
  fireEvent.click(screen.getByRole('option', { name }))
}

const pickDestination = (name: RegExp) => {
  fireEvent.click(screen.getByRole('combobox', { name: 'Saved in' }))
  fireEvent.click(screen.getByRole('option', { name }))
}

describe('ProjectDetailController', () => {
  it('lists each skill with the files it checks', async () => {
    serveProject()
    renderPage()

    const skill = await screen.findByRole('listitem', { name: 'errors-wrapped' })
    expect(within(skill).getByText('Go error handling rules')).toBeInTheDocument()
    expect(within(skill).getByText('**/*.go')).toBeInTheDocument()
    expect(within(skill).getByText('Saved in repo')).toBeInTheDocument()
    const global = screen.getByRole('listitem', { name: 'house-style' })
    expect(within(global).getByText('global')).toBeInTheDocument()
  })

  it('checks a picked folder with a skill', async () => {
    serveProject()
    let body: unknown
    server.use(
      http.put(`${BASE}/checks`, async ({ request }) => {
        body = await request.json()
        return HttpResponse.json(checks)
      })
    )
    renderPage()

    fireEvent.click(await screen.findByRole('button', { name: 'Check files with a skill' }))
    fireEvent.click(await screen.findByRole('button', { name: 'internal' }))
    pickSkill('errors-wrapped')
    fireEvent.click(screen.getByRole('button', { name: 'Save check' }))

    await waitFor(() =>
      expect(body).toEqual({ skill: 'errors-wrapped', pattern: 'internal/**', destination: 'repo' })
    )
  })

  it('sends a custom pattern as typed', async () => {
    serveProject()
    let body: unknown
    server.use(
      http.put(`${BASE}/checks`, async ({ request }) => {
        body = await request.json()
        return HttpResponse.json(checks)
      })
    )
    renderPage()

    fireEvent.click(await screen.findByRole('button', { name: 'Check files with a skill' }))
    pickSkill('house-style')
    fireEvent.change(screen.getByLabelText('Custom pattern'), {
      target: { value: 'cmd/**/*_test.go' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Save check' }))

    await waitFor(() =>
      expect(body).toEqual({
        skill: 'house-style',
        pattern: 'cmd/**/*_test.go',
        destination: 'repo',
      })
    )
  })

  it('replaces the edited check with one saved on this machine', async () => {
    serveProject()
    let body: unknown
    server.use(
      http.put(`${BASE}/checks`, async ({ request }) => {
        body = await request.json()
        return HttpResponse.json(checks)
      })
    )
    renderPage()

    fireEvent.click(
      await screen.findByRole('button', { name: 'Edit check **/*.go of errors-wrapped' })
    )
    fireEvent.click(await screen.findByRole('button', { name: 'main.go' }))
    pickDestination(/this machine/)
    fireEvent.click(screen.getByRole('button', { name: 'Save check' }))

    await waitFor(() =>
      expect(body).toEqual({
        skill: 'errors-wrapped',
        pattern: 'main.go',
        destination: 'machine',
        replace: { pattern: '**/*.go', destination: 'repo' },
      })
    )
  })

  it('turns off this machine, with the reason, for a project the server says cannot use it', async () => {
    serveProject()
    const noRemote = 'this project has no remote, so it has no machine-level rules'
    server.use(
      http.get(`${BASE}/checks`, () =>
        HttpResponse.json({ ...checks, machine_available: false, machine_reason: noRemote })
      )
    )
    renderPage()

    fireEvent.click(await screen.findByRole('button', { name: 'Check files with a skill' }))

    expect(screen.getByText(new RegExp(noRemote))).toBeInTheDocument()
    fireEvent.click(screen.getByRole('combobox', { name: 'Saved in' }))
    expect(screen.getByRole('option', { name: /this machine/ })).toHaveAttribute(
      'aria-disabled',
      'true'
    )
  })

  it('removes a check', async () => {
    serveProject()
    let body: unknown
    server.use(
      http.delete(`${BASE}/checks`, async ({ request }) => {
        body = await request.json()
        return HttpResponse.json({ skills: [{ ...checks.skills[0], checks: [] }] })
      })
    )
    renderPage()

    fireEvent.click(
      await screen.findByRole('button', { name: 'Remove check **/*.go of errors-wrapped' })
    )
    fireEvent.click(screen.getByRole('button', { name: 'Remove check' }))

    await waitFor(() =>
      expect(body).toEqual({ skill: 'errors-wrapped', pattern: '**/*.go', destination: 'repo' })
    )
  })

  it('asks before removing a check saved on this machine, in plain words', async () => {
    serveProject()
    server.use(
      http.get(`${BASE}/checks`, () =>
        HttpResponse.json({
          ...checks,
          skills: [
            { ...checks.skills[0], checks: [{ pattern: '**/*.go', destination: 'machine' }] },
          ],
        })
      )
    )
    renderPage()

    fireEvent.click(
      await screen.findByRole('button', { name: 'Remove check **/*.go of errors-wrapped' })
    )

    expect(screen.getByText(/saved in this machine/)).toBeInTheDocument()
  })

  it('shows the root judge context files and which are missing', async () => {
    serveProject()
    renderPage()

    const agents = await screen.findByRole('listitem', { name: 'AGENTS.md' })
    expect(within(agents).getByText('always')).toBeInTheDocument()
    expect(within(agents).queryByText('not found')).not.toBeInTheDocument()
    expect(
      within(screen.getByRole('listitem', { name: 'CLAUDE.md' })).getByText('not found')
    ).toBeInTheDocument()
    expect(
      within(screen.getByRole('listitem', { name: 'docs/architecture.md' })).getByText('missing')
    ).toBeInTheDocument()
  })

  it('saves the picked context files', async () => {
    serveProject()
    let body: unknown
    server.use(
      http.put(`${BASE}/context`, async ({ request }) => {
        body = await request.json()
        return HttpResponse.json(context)
      })
    )
    renderPage()

    fireEvent.click(await screen.findByRole('button', { name: 'Pick files' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Open docs' }))
    fireEvent.click(await screen.findByRole('button', { name: 'style.md' }))
    fireEvent.click(screen.getByRole('button', { name: 'Save context files' }))

    await waitFor(() => expect(body).toEqual({ picked: ['docs/architecture.md', 'docs/style.md'] }))
  })

  it('shows the error when a context file is refused', async () => {
    serveProject()
    server.use(
      http.put(`${BASE}/context`, () =>
        HttpResponse.json({ error: 'docs/architecture.md: no such file' }, { status: 400 })
      )
    )
    renderPage()

    fireEvent.click(
      await screen.findByRole('button', { name: 'Remove docs/architecture.md from the context' })
    )

    expect(await screen.findByRole('alert')).toHaveTextContent('docs/architecture.md: no such file')
  })
})
