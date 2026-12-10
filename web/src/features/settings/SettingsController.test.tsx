import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { Provider } from 'react-redux'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { makeStore } from '@store/store'
import { setProjects } from '@store/filters/filtersSlice'
import { logger } from '@shared/utils/logger'
import { rawJudgeChoices, rawProject, rawSettings } from '@test/payloads'
import { server } from '@test/server'
import { SettingsController } from './SettingsController'
import type { EditableLevel } from '@api/apiTypes'

const serve = (level: EditableLevel) =>
  server.use(
    http.get('/api/projects', () =>
      HttpResponse.json({ data: [rawProject('k1', 'acme'), rawProject('k2', 'tools')] })
    ),
    http.get('/api/agents', () => HttpResponse.json({ data: [] })),
    http.get('/api/settings', () =>
      HttpResponse.json({
        data: { settings: rawSettings(), editable_level: level, ...rawJudgeChoices },
      })
    )
  )

const renderPage = (projects: string[]) => {
  const store = makeStore()
  store.dispatch(setProjects(projects))
  render(
    <Provider store={store}>
      <SettingsController />
    </Provider>
  )
  return store
}

type SavedRequest = { projects: string[]; body: unknown }

const recordPuts = (level: EditableLevel) => {
  const puts: SavedRequest[] = []
  server.use(
    http.put('/api/settings', async ({ request }) => {
      const body = (await request.json()) as { skill_ttl_minutes: number }
      puts.push({ projects: new URL(request.url).searchParams.getAll('project'), body })
      return HttpResponse.json({
        data: {
          settings: rawSettings(body.skill_ttl_minutes),
          editable_level: level,
          ...rawJudgeChoices,
        },
      })
    })
  )
  return puts
}

const changeTtlAndSave = async (value: string) => {
  fireEvent.change(await screen.findByLabelText('Skill TTL (minutes)'), { target: { value } })
  fireEvent.click(screen.getByRole('button', { name: 'Save settings' }))
}

describe('SettingsController', () => {
  afterEach(() => vi.restoreAllMocks())

  it('edits the machine defaults when no project is selected', async () => {
    serve('global')
    renderPage([])

    expect(await screen.findByText(/These are the machine defaults/)).toBeInTheDocument()
    expect(screen.getByLabelText('Skill TTL (minutes)')).toBeEnabled()
    const puts = recordPuts('global')
    await changeTtlAndSave('45')

    await waitFor(() => expect(puts).toEqual([{ projects: [], body: rawSettings(45) }]))
  })

  it('edits one project’s overrides of the machine defaults', async () => {
    serve('project')
    renderPage(['k1'])

    expect(await screen.findByText(/override the machine defaults for acme/)).toBeInTheDocument()
    const puts = recordPuts('project')
    await changeTtlAndSave('45')

    await waitFor(() => expect(puts).toEqual([{ projects: ['k1'], body: rawSettings(45) }]))
  })

  it('does not carry a save’s message over to another selection', async () => {
    serve('project')
    recordPuts('project')
    const store = renderPage(['k1'])
    await changeTtlAndSave('45')
    expect(await screen.findByRole('status')).toHaveTextContent('Saved the settings of acme.')

    store.dispatch(setProjects(['k2']))

    expect(await screen.findByText(/override the machine defaults for tools/)).toBeInTheDocument()
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
  })

  it('never saves one selection’s draft into the next selection', async () => {
    let releaseTools: () => void = () => undefined
    const toolsGate = new Promise<void>((resolve) => {
      releaseTools = resolve
    })
    serve('project')
    server.use(
      http.get('/api/settings', async ({ request }) => {
        const project = new URL(request.url).searchParams.get('project')
        if (project === 'k2') await toolsGate
        return HttpResponse.json({
          data: {
            settings: rawSettings(project === 'k2' ? 10 : 30),
            editable_level: 'project',
            ...rawJudgeChoices,
          },
        })
      })
    )
    const puts = recordPuts('project')
    const store = renderPage(['k1'])
    fireEvent.change(await screen.findByLabelText('Skill TTL (minutes)'), {
      target: { value: '45' },
    })

    store.dispatch(setProjects(['k2']))

    await waitFor(() =>
      expect(screen.queryByRole('button', { name: 'Save settings' })).not.toBeInTheDocument()
    )
    expect(screen.queryByLabelText('Skill TTL (minutes)')).not.toBeInTheDocument()
    releaseTools()
    expect(await screen.findByLabelText('Skill TTL (minutes)')).toHaveValue('10')
    expect(screen.getByRole('button', { name: 'Save settings' })).toBeDisabled()
    expect(puts).toEqual([])
  })

  it('is read-only when the selection has no single settings file', async () => {
    serve('none')
    renderPage(['k1', 'k2'])

    expect(await screen.findByText(/Pick one project to edit its settings/)).toBeInTheDocument()
    expect(screen.getByLabelText('Skill TTL (minutes)')).toBeDisabled()
    expect(screen.getByLabelText('Session TTL (hours)')).toBeDisabled()
    expect(screen.queryByRole('button', { name: 'Save settings' })).not.toBeInTheDocument()
  })

  it('sends nothing when the selection turns read-only with an edited draft', async () => {
    serve('project')
    const puts = recordPuts('project')
    const store = renderPage(['k1'])
    fireEvent.change(await screen.findByLabelText('Skill TTL (minutes)'), {
      target: { value: '45' },
    })
    serve('none')

    store.dispatch(setProjects(['k1', 'k2']))

    expect(await screen.findByText(/Pick one project to edit its settings/)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Save settings' })).not.toBeInTheDocument()
    expect(puts).toEqual([])
  })

  it('edits every judge setting in its own Judge section', async () => {
    const skillMap = [{ path: '**/*.go', skill: 'go' }]
    server.use(
      http.get('/api/projects', () => HttpResponse.json({ data: [] })),
      http.get('/api/agents', () => HttpResponse.json({ data: [] })),
      http.get('/api/settings', () =>
        HttpResponse.json({
          data: {
            settings: {
              ...rawSettings(),
              judge: { checker_model: 'claude-sonnet-5-5', skill_map: skillMap },
            },
            editable_level: 'global',
            ...rawJudgeChoices,
          },
        })
      )
    )
    const puts = recordPuts('global')
    renderPage([])

    const judge = await screen.findByRole('region', { name: 'Judge' })
    expect(within(judge).getByRole('combobox', { name: 'Checker model' })).toHaveTextContent(
      'Sonnet 5.5'
    )
    const parentModel = within(judge).getByRole('combobox', { name: 'Parent model' })
    expect(parentModel).toHaveTextContent('Opus 5.5 (default)')
    const checkerEffort = within(judge).getByRole('combobox', { name: 'Checker effort' })
    expect(checkerEffort).toHaveTextContent('medium (default)')

    fireEvent.click(parentModel)
    expect(screen.getAllByRole('option').map((option) => option.textContent)).toEqual([
      'Opus 5.5 (default)',
      'Opus 5.5',
      'Sonnet 5.5',
      'Haiku 5.5',
      'Fable 5.2',
    ])
    fireEvent.click(screen.getByRole('option', { name: 'Fable 5.2' }))
    fireEvent.click(within(judge).getByRole('switch', { name: 'Judge on' }))
    fireEvent.click(checkerEffort)
    fireEvent.click(screen.getByRole('option', { name: 'high' }))
    fireEvent.change(within(judge).getByLabelText('Max checkers'), { target: { value: '8' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save settings' }))

    await waitFor(() =>
      expect(puts).toEqual([
        {
          projects: [],
          body: {
            ...rawSettings(),
            judge: {
              checker_model: 'claude-sonnet-5-5',
              skill_map: skillMap,
              enabled: true,
              parent_model: 'claude-fable-5-2',
              checker_effort: 'high',
              max_checkers: 8,
            },
          },
        },
      ])
    )
  })

  it('does not save a judge limit that is not a whole number', async () => {
    serve('project')
    renderPage(['k1'])

    const judge = await screen.findByRole('region', { name: 'Judge' })
    fireEvent.change(within(judge).getByLabelText('Concurrency'), { target: { value: '2.5' } })

    expect(screen.getByRole('button', { name: 'Save settings' })).toBeDisabled()
  })

  it('shows the server’s reason when it refuses a save', async () => {
    vi.spyOn(logger, 'error').mockImplementation(() => undefined)
    serve('project')
    server.use(
      http.put('/api/settings', () =>
        HttpResponse.json(
          { error: 'skill_ttl_minutes: 0 cannot override the machine value 30' },
          { status: 400 }
        )
      )
    )
    renderPage(['k1'])

    const ttl = await screen.findByLabelText('Skill TTL (minutes)')
    fireEvent.change(ttl, { target: { value: '0' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save settings' }))

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'skill_ttl_minutes: 0 cannot override the machine value 30'
    )
  })
})
