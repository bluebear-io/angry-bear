import { fireEvent, render, screen } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { Provider } from 'react-redux'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { makeStore } from '@store/store'
import { setProjects } from '@store/filters/filtersSlice'
import { logger } from '@shared/utils/logger'
import { rawProject, rawSettings } from '@test/payloads'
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
      HttpResponse.json({ data: { settings: rawSettings(), editable_level: level } })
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
}

describe('SettingsController', () => {
  afterEach(() => vi.restoreAllMocks())

  it('edits the machine defaults when no project is selected', async () => {
    serve('global')
    renderPage([])

    expect(await screen.findByText(/These are the machine defaults/)).toBeInTheDocument()
    expect(screen.getByLabelText('Skill TTL (minutes)')).toBeEnabled()
    expect(screen.getByRole('button', { name: 'Save settings' })).toBeInTheDocument()
  })

  it('edits one project’s overrides of the machine defaults', async () => {
    serve('project')
    renderPage(['k1'])

    expect(await screen.findByText(/override the machine defaults for acme/)).toBeInTheDocument()
    expect(screen.getByLabelText('Skill TTL (minutes)')).toBeEnabled()
  })

  it('is read-only when the selection has no single settings file', async () => {
    serve('none')
    renderPage(['k1', 'k2'])

    expect(await screen.findByText(/Pick one project to edit its settings/)).toBeInTheDocument()
    expect(screen.getByLabelText('Skill TTL (minutes)')).toBeDisabled()
    expect(screen.getByLabelText('Session TTL (hours)')).toBeDisabled()
    expect(screen.queryByRole('button', { name: 'Save settings' })).not.toBeInTheDocument()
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
