import { act, renderHook, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import type { JsonBodyType } from 'msw'
import { Provider } from 'react-redux'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { apiLogic } from '@api/apiLogic'
import { useLiveStream } from '@api/liveStream'
import { logger } from '@shared/utils/logger'
import { makeStore } from '@store/store'
import type { FilterArg } from '@api/apiTypes'
import { FakeEventSource } from '../test/fakeEventSource'
import { server } from '../test/server'

const runningSummary = {
  status: 'running',
  refused: false,
  blocking: 0,
  warnings: 0,
  total_cost: 0,
}

const runMeta = (id: string, summary: object = runningSummary) => ({
  id,
  top: '/repo',
  branch: 'main',
  session: 's1',
  started: '2026-12-08T10:00:00Z',
  checkers: [],
  summary,
})

const event = (path: string) => ({
  time: '10:00',
  action: 'BLOCK',
  project: 'repo',
  key: 'github.com/acme/repo',
  session: 's1',
  agent: 'claude',
  tool: 'Edit',
  skill: 'go',
  path,
  is_block: true,
  is_load: false,
  is_expire: false,
})

const settings = {
  settings: {
    skill_paths: [],
    state_ttl_hours: 1,
    skill_ttl_minutes: 1,
    default_agent: 'claude',
    ignore_patterns: [],
  },
  editable_level: 'global',
}

const anger = { score: 0, level: 'calm', next: 5 }

const ALL: FilterArg = { projects: [], agents: [], range: '24h' }

type Endpoint =
  | 'projects'
  | 'agents'
  | 'skills'
  | 'checks'
  | 'context'
  | 'settings'
  | 'events'
  | 'runs'
  | 'anger'
  | 'run'

const RESPONSES: Record<Endpoint, [string, JsonBodyType]> = {
  projects: ['/api/projects', []],
  agents: ['/api/agents', []],
  skills: ['/api/skills', []],
  checks: ['/api/projects/k1/checks', { machine_available: true, skills: [] }],
  context: ['/api/projects/k1/context', { always: [], picked: [] }],
  settings: ['/api/settings', settings],
  events: ['/api/events', []],
  runs: ['/api/judge/runs', []],
  anger: ['/api/anger', anger],
  run: ['/api/judge/runs/r1', { meta: runMeta('r1'), events: [], summary: runningSummary }],
}

// Serves every endpoint and counts the requests each one gets.
const countCalls = () => {
  const calls = Object.fromEntries(Object.keys(RESPONSES).map((name) => [name, 0])) as Record<
    Endpoint,
    number
  >
  server.use(
    ...Object.entries(RESPONSES).map(([name, [path, data]]) =>
      http.get(path, () => {
        calls[name as Endpoint] += 1
        // The project routes answer with the shape itself, not wrapped in data.
        return HttpResponse.json(path.startsWith('/api/projects/') ? data : { data })
      })
    )
  )
  return calls
}

const setup = () => {
  const store = makeStore()
  const wrapper = ({ children }: { children: ReactNode }) => (
    <Provider store={store}>{children}</Provider>
  )
  const view = renderHook(() => useLiveStream(), { wrapper })
  const source = FakeEventSource.instances[0]
  const emit = (name: string, data: unknown) => act(() => source.emit(name, data))
  const state = () => store.getState()
  return { store, view, source, emit, state }
}

// Subscribes to every endpoint, as the open pages would, and waits for the first load.
const loadAll = async (store: ReturnType<typeof makeStore>, calls: Record<Endpoint, number>) => {
  const { endpoints } = apiLogic
  await act(async () => {
    store.dispatch(endpoints.getProjects.initiate())
    store.dispatch(endpoints.getAgents.initiate())
    store.dispatch(endpoints.getSkills.initiate(ALL))
    store.dispatch(endpoints.getProjectChecks.initiate('k1'))
    store.dispatch(endpoints.getProjectContext.initiate('k1'))
    store.dispatch(endpoints.getSettings.initiate({ projects: [] }))
    store.dispatch(endpoints.getEvents.initiate(ALL))
    store.dispatch(endpoints.getJudgeRuns.initiate(ALL))
    store.dispatch(endpoints.getAnger.initiate({ projects: [], agents: [] }))
    store.dispatch(endpoints.getJudgeRun.initiate('r1'))
  })
  await waitFor(() => expect(Object.values(calls).every((count) => count === 1)).toBe(true))
}

const refetched = (calls: Record<Endpoint, number>) =>
  (Object.keys(calls) as Endpoint[]).filter((name) => calls[name] > 1).sort()

describe('useLiveStream', () => {
  beforeEach(() => {
    FakeEventSource.instances = []
    vi.stubGlobal('EventSource', FakeEventSource)
  })

  afterEach(() => {
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
  })

  it('opens one stream and closes it on unmount', () => {
    const { view, source } = setup()

    expect(FakeEventSource.instances).toHaveLength(1)
    expect(source.url).toBe('/api/stream')

    view.unmount()
    expect(source.closed).toBe(true)
  })

  it('refetches everything after a snapshot', async () => {
    const calls = countCalls()
    const { store, emit } = setup()
    await loadAll(store, calls)

    emit('snapshot', { runs_dir_ready: true })

    await waitFor(() => expect(refetched(calls)).toEqual(Object.keys(RESPONSES).sort()))
  })

  it('refetches every filtered view on a projects message', async () => {
    const calls = countCalls()
    const { store, emit } = setup()
    await loadAll(store, calls)

    emit('projects', {})

    await waitFor(() =>
      expect(refetched(calls)).toEqual([
        'agents',
        'anger',
        'checks',
        'context',
        'events',
        'projects',
        'runs',
        'settings',
        'skills',
      ])
    )
  })

  it('refetches events and anger on a new event', async () => {
    const calls = countCalls()
    const { store, emit } = setup()
    await loadAll(store, calls)

    emit('event', event('/new.go'))

    await waitFor(() => expect(refetched(calls)).toEqual(['anger', 'events']))
  })

  it('refetches anger on an anger message', async () => {
    const calls = countCalls()
    const { store, emit } = setup()
    await loadAll(store, calls)

    emit('anger', {})

    await waitFor(() => expect(refetched(calls)).toEqual(['anger']))
  })

  it('patches the open run and refetches the run list on a run message', async () => {
    const calls = countCalls()
    const { store, emit, state } = setup()
    await loadAll(store, calls)

    const refused = { ...runningSummary, status: 'fail', refused: true, blocking: 1 }
    emit('run', { ...runMeta('r1', refused), project: 'github.com/acme/repo' })

    expect(apiLogic.endpoints.getJudgeRun.select('r1')(state()).data?.summary).toMatchObject({
      status: 'fail',
      refused: true,
    })
    await waitFor(() => expect(refetched(calls)).toEqual(['anger', 'runs']))
  })

  it('appends a run event to the open run', async () => {
    const calls = countCalls()
    const { store, emit, state } = setup()
    await loadAll(store, calls)

    emit('run_event', {
      run_id: 'r1',
      event: {
        type: 'finding',
        at: '2026-12-08T10:01:00Z',
        file: 'a.go',
        line: 3,
        severity: 'block',
        summary: 'bad',
      },
    })

    const run = apiLogic.endpoints.getJudgeRun.select('r1')(state()).data
    expect(run?.events).toHaveLength(1)
    expect(run?.events[0]).toMatchObject({ type: 'finding', file: 'a.go', summary: 'bad' })
  })

  it('does not create a run detail entry from a run_event', () => {
    const { emit, state } = setup()
    emit('run_event', { run_id: 'r9', event: { type: 'text', at: '2026-12-08T10:00:00Z' } })

    expect(apiLogic.endpoints.getJudgeRun.select('r9')(state()).data).toBeUndefined()
  })

  it('logs a malformed message and keeps applying later ones', async () => {
    const error = vi.spyOn(logger, 'error').mockImplementation(() => undefined)
    const calls = countCalls()
    const { store, emit } = setup()
    await loadAll(store, calls)

    emit('event', '{not json')
    emit('run', { nope: true })
    emit('event', event('/ok.go'))

    expect(error).toHaveBeenCalledTimes(2)
    await waitFor(() => expect(refetched(calls)).toEqual(['anger', 'events']))
  })

  it('logs a stream error and reconnects once the connection is closed', () => {
    vi.useFakeTimers()
    const error = vi.spyOn(logger, 'error').mockImplementation(() => undefined)
    const { view, source } = setup()

    act(() => {
      source.close()
      source.emit('error', '')
    })
    expect(error).toHaveBeenCalled()
    expect(FakeEventSource.instances).toHaveLength(1)

    act(() => {
      vi.advanceTimersByTime(5000)
    })
    expect(FakeEventSource.instances).toHaveLength(2)

    view.unmount()
    expect(FakeEventSource.instances[1].closed).toBe(true)
    vi.useRealTimers()
  })

  it('does not reconnect a stream the browser is retrying itself', () => {
    vi.useFakeTimers()
    vi.spyOn(logger, 'error').mockImplementation(() => undefined)
    const { source } = setup()

    act(() => source.emit('error', ''))
    act(() => {
      vi.advanceTimersByTime(5000)
    })

    expect(FakeEventSource.instances).toHaveLength(1)
    vi.useRealTimers()
  })
})
