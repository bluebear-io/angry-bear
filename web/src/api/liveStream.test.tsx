import { act, renderHook, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { Provider } from 'react-redux'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { apiLogic } from '@api/apiLogic'
import { useLiveStream } from '@api/liveStream'
import { logger } from '@shared/utils/logger'
import { makeStore } from '@store/store'
import { FakeEventSource } from '../test/fakeEventSource'
import { server } from '../test/server'

const runMeta = (id: string) => ({
  id,
  top: '/repo',
  branch: 'main',
  session: 's1',
  started: '2026-12-08T10:00:00Z',
  checkers: [],
})

const event = (path: string) => ({
  time: '10:00',
  action: 'BLOCK',
  project: 'repo',
  session: 's1',
  agent: 'claude',
  tool: 'Edit',
  skill: 'go',
  path,
  is_block: true,
  is_load: false,
  is_expire: false,
})

const anger = (score: number, level: string) => ({ score, level, next: 5 })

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

  it('replaces cached state from a snapshot, then applies deltas', async () => {
    server.use(
      http.get('/api/judge/runs/r1', () =>
        HttpResponse.json({ data: { meta: runMeta('r1'), events: [] } })
      )
    )
    const { store, emit, state } = setup()
    emit('snapshot', {
      skills: [],
      events: [event('/old.go')],
      runs: [runMeta('r1')],
      anger: anger(0, 'calm'),
    })
    expect(apiLogic.endpoints.getEvents.select()(state()).data).toHaveLength(1)

    emit('event', event('/new.go'))
    expect(
      apiLogic.endpoints.getEvents
        .select()(state())
        .data?.map((e) => e.path)
    ).toEqual(['/old.go', '/new.go'])
    expect(apiLogic.endpoints.getEvents.select()(state()).data?.[1].isBlock).toBe(true)

    await act(async () => {
      await store.dispatch(apiLogic.endpoints.getJudgeRun.initiate('r1'))
    })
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

    emit('anger', { ...anger(3, 'grumpy'), last_violation_at: '2026-12-08T10:01:00Z' })
    expect(apiLogic.endpoints.getAnger.select()(state()).data).toMatchObject({
      score: 3,
      level: 'grumpy',
      lastViolationAt: '2026-12-08T10:01:00Z',
    })

    emit('skills', [
      { name: 'go', description: 'd', source: 's', agent: 'claude', loaded_by: ['claude'] },
    ])
    expect(apiLogic.endpoints.getSkills.select()(state()).data?.[0].loadedBy).toEqual(['claude'])
  })

  it('discards stale cached state when a reconnect snapshot arrives', () => {
    const { emit, state } = setup()
    const snapshot = { skills: [], runs: [], anger: anger(0, 'calm') }
    emit('snapshot', { ...snapshot, events: [event('/a.go'), event('/b.go')] })
    emit('snapshot', { ...snapshot, events: [event('/c.go')] })

    expect(
      apiLogic.endpoints.getEvents
        .select()(state())
        .data?.map((e) => e.path)
    ).toEqual(['/c.go'])
  })

  it('inserts a run missing from the list and ignores a duplicate', () => {
    const { emit, state } = setup()
    emit('snapshot', {
      skills: [],
      events: [],
      runs: [runMeta('r1')],
      anger: anger(0, 'calm'),
    })

    emit('run', runMeta('r2'))
    emit('run', runMeta('r2'))

    expect(
      apiLogic.endpoints.getJudgeRuns
        .select()(state())
        .data?.map((r) => r.id)
    ).toEqual(['r2', 'r1'])
  })

  it('does not create a run detail entry from a run_event', () => {
    const { emit, state } = setup()
    emit('run_event', { run_id: 'r9', event: { type: 'text', at: '2026-12-08T10:00:00Z' } })

    expect(apiLogic.endpoints.getJudgeRun.select('r9')(state()).data).toBeUndefined()
  })

  it('logs a malformed message and keeps applying later ones', () => {
    const error = vi.spyOn(logger, 'error').mockImplementation(() => undefined)
    const { emit, state } = setup()
    emit('snapshot', { skills: [], events: [], runs: [], anger: anger(0, 'calm') })

    emit('event', '{not json')
    emit('run', { nope: true })
    emit('event', event('/ok.go'))

    expect(error).toHaveBeenCalledTimes(2)
    expect(apiLogic.endpoints.getEvents.select()(state()).data).toHaveLength(1)
  })

  it('refetches a cached run detail after a snapshot', async () => {
    let calls = 0
    server.use(
      http.get('/api/judge/runs/r1', () => {
        calls += 1
        return HttpResponse.json({ data: { meta: runMeta('r1'), events: [] } })
      })
    )
    const { store, emit } = setup()
    await act(async () => {
      store.dispatch(apiLogic.endpoints.getJudgeRun.initiate('r1'))
    })
    await waitFor(() => expect(calls).toBe(1))

    emit('snapshot', { skills: [], events: [], runs: [], anger: anger(0, 'calm') })

    await waitFor(() => expect(calls).toBe(2))
  })
})
