import { act, renderHook, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { Provider } from 'react-redux'
import type { ReactNode } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { useGlobalFilters } from '@shared/hooks/useGlobalFilters'
import { logger } from '@shared/utils/logger'
import { makeStore } from '@store/store'
import { server } from '@test/server'

const STORAGE_KEY = 'angry-bear.filters'

const detected = (key: string, skipped = false) => ({
  key,
  name: key,
  roots: [`/work/${key}`],
  last_hook_at: '2026-12-09T10:00:00Z',
  agents: { claude: '2026-12-09T10:00:00Z' },
  skill_count: 1,
  skipped,
})

const serveProjects = (keys: string[]) =>
  server.use(
    http.get('/api/projects', () => HttpResponse.json({ data: keys.map((key) => detected(key)) }))
  )

const renderFilters = () => {
  const store = makeStore()
  const wrapper = ({ children }: { children: ReactNode }) => (
    <Provider store={store}>{children}</Provider>
  )
  return renderHook(() => useGlobalFilters(), { wrapper })
}

describe('useGlobalFilters', () => {
  afterEach(() => vi.restoreAllMocks())

  it('starts with every project, every agent and the last 24 hours', () => {
    serveProjects([])
    const { result } = renderFilters()

    expect(result.current.filters).toEqual({ projects: [], agents: [], range: '24h' })
    expect(result.current.queryArg).toEqual({ projects: [], agents: [], range: '24h' })
  })

  it('keeps a selection in sessionStorage across a remount', () => {
    serveProjects(['acme', 'tools'])
    const first = renderFilters()

    act(() => {
      first.result.current.setProjects(['acme'])
      first.result.current.setAgents(['cursor'])
      first.result.current.setRange('7d')
    })
    first.unmount()

    expect(JSON.parse(sessionStorage.getItem(STORAGE_KEY) ?? 'null')).toEqual({
      projects: ['acme'],
      agents: ['cursor'],
      range: '7d',
    })
    const second = renderFilters()
    expect(second.result.current.queryArg).toEqual({
      projects: ['acme'],
      agents: ['cursor'],
      range: '7d',
    })
  })

  it('drops a saved project the server no longer detects', async () => {
    sessionStorage.setItem(
      STORAGE_KEY,
      JSON.stringify({ projects: ['gone', 'acme'], agents: [], range: '24h' })
    )
    serveProjects(['acme'])
    const { result } = renderFilters()

    await waitFor(() => expect(result.current.filters.projects).toEqual(['acme']))
    expect(JSON.parse(sessionStorage.getItem(STORAGE_KEY) ?? 'null').projects).toEqual(['acme'])
  })

  it('drops a saved project once it is skipped', async () => {
    sessionStorage.setItem(
      STORAGE_KEY,
      JSON.stringify({ projects: ['acme', 'tools'], agents: [], range: '24h' })
    )
    server.use(
      http.get('/api/projects', () =>
        HttpResponse.json({ data: [detected('acme'), detected('tools', true)] })
      )
    )
    const { result } = renderFilters()

    await waitFor(() => expect(result.current.filters.projects).toEqual(['acme']))
  })

  it('ignores a malformed saved value', () => {
    vi.spyOn(logger, 'warn').mockImplementation(() => undefined)
    sessionStorage.setItem(STORAGE_KEY, JSON.stringify({ projects: 'acme', range: '1y' }))
    serveProjects([])
    const { result } = renderFilters()

    expect(result.current.filters).toEqual({ projects: [], agents: [], range: '24h' })
  })
})
