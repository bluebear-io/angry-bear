import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { Provider } from 'react-redux'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { apiLogic } from '@api/apiLogic'
import { logger } from '@shared/utils/logger'
import { makeStore } from '@store/store'
import { server } from '@test/server'
import { ProjectsController } from './ProjectsController'

const project = (key: string, name: string, skipped = false) => ({
  key,
  name,
  roots: [`/work/${name}`],
  last_hook_at: '2026-12-09T10:00:00Z',
  agents: { claude: '2026-12-09T10:00:00Z', cursor: '2026-12-08T10:00:00Z' },
  skill_count: 3,
  skipped,
})

const renderPage = () =>
  render(
    <Provider store={makeStore()}>
      <ProjectsController />
    </Provider>
  )

const rowOf = (name: string) => screen.getByRole('row', { name: new RegExp(name) })

describe('ProjectsController', () => {
  afterEach(() => vi.restoreAllMocks())

  it('lists each project with its agents and skill count', async () => {
    server.use(
      http.get('/api/projects', () =>
        HttpResponse.json({ data: [project('k1', 'acme'), project('k2', 'tools', true)] })
      )
    )
    renderPage()

    const row = await screen.findByRole('row', { name: /acme/ })
    expect(within(row).getByText('claude')).toBeInTheDocument()
    expect(within(row).getByText('cursor')).toBeInTheDocument()
    expect(within(row).getByText('3')).toBeInTheDocument()
    expect(within(row).getByRole('switch')).toBeChecked()
    expect(within(rowOf('tools')).getByRole('switch')).not.toBeChecked()
    expect(within(rowOf('tools')).getByText('skipped')).toBeInTheDocument()
  })

  it('shows the row as skipped before the server answers', async () => {
    let body: unknown
    let release: () => void = () => undefined
    const gate = new Promise<void>((resolve) => {
      release = resolve
    })
    let skippedOnServer = false
    server.use(
      http.get('/api/projects', () =>
        HttpResponse.json({ data: [project('k1', 'acme', skippedOnServer)] })
      ),
      http.put('/api/projects/skip', async ({ request }) => {
        body = await request.json()
        await gate
        skippedOnServer = true
        return HttpResponse.json({ data: [project('k1', 'acme', true)] })
      })
    )
    renderPage()

    fireEvent.click(within(await screen.findByRole('row', { name: /acme/ })).getByRole('switch'))

    expect(within(rowOf('acme')).getByText('skipped')).toBeInTheDocument()
    expect(within(rowOf('acme')).getByRole('switch')).not.toBeChecked()
    await waitFor(() => expect(body).toEqual({ key: 'k1', skipped: true }))
    expect(within(rowOf('acme')).getByRole('switch')).toBeDisabled()
    release()
    await waitFor(() => expect(within(rowOf('acme')).getByRole('switch')).toBeEnabled())
    expect(within(rowOf('acme')).getByText('skipped')).toBeInTheDocument()
    expect(within(rowOf('acme')).getByRole('switch')).not.toBeChecked()
  })

  it('keeps the requested value when a refetch returns the old one mid-request', async () => {
    let release: () => void = () => undefined
    const gate = new Promise<void>((resolve) => {
      release = resolve
    })
    let served = false
    let skippedOnServer = false
    const store = makeStore()
    server.use(
      http.get('/api/projects', () => {
        // The real server would still report skipped:false until the PUT lands.
        served = true
        return HttpResponse.json({ data: [project('k1', 'acme', skippedOnServer)] })
      }),
      http.put('/api/projects/skip', async () => {
        await gate
        skippedOnServer = true
        return HttpResponse.json({ data: [project('k1', 'acme', true)] })
      })
    )
    render(
      <Provider store={store}>
        <ProjectsController />
      </Provider>
    )

    fireEvent.click(within(await screen.findByRole('row', { name: /acme/ })).getByRole('switch'))
    served = false
    void store.dispatch(apiLogic.endpoints.getProjects.initiate(undefined, { forceRefetch: true }))
    await waitFor(() => expect(served).toBe(true))
    await new Promise((resolve) => setTimeout(resolve, 50))

    expect(within(rowOf('acme')).getByRole('switch')).not.toBeChecked()
    expect(within(rowOf('acme')).getByText('skipped')).toBeInTheDocument()
    release()
    await waitFor(() => expect(within(rowOf('acme')).getByRole('switch')).toBeEnabled())
  })

  it('reverts the switch and shows the error when the server rejects it', async () => {
    const error = vi.spyOn(logger, 'error').mockImplementation(() => undefined)
    server.use(
      http.get('/api/projects', () => HttpResponse.json({ data: [project('k1', 'acme')] })),
      http.put('/api/projects/skip', () =>
        HttpResponse.json({ error: 'disk full' }, { status: 500 })
      )
    )
    renderPage()

    fireEvent.click(within(await screen.findByRole('row', { name: /acme/ })).getByRole('switch'))

    expect(await screen.findByRole('alert')).toHaveTextContent('disk full')
    await waitFor(() => expect(within(rowOf('acme')).getByRole('switch')).toBeChecked())
    expect(within(rowOf('acme')).queryByText('skipped')).not.toBeInTheDocument()
    expect(error).toHaveBeenCalled()
  })
})
