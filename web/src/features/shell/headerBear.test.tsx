import { act, render, screen, waitFor, within } from '@testing-library/react'
import {
  RouterProvider,
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
} from '@tanstack/react-router'
import { http, HttpResponse } from 'msw'
import { Provider } from 'react-redux'
import { describe, expect, it } from 'vitest'
import { apiLogic } from '@api/apiLogic'
import { setToken } from '@store/session/sessionSlice'
import { makeStore } from '@store/store'
import { server } from '@test/server'
import { AppShellController } from './AppShellController'

const GRUMPY = {
  score: 2,
  level: 'grumpy',
  next: 5,
  last_violation_at: '2026-12-09T10:00:00Z',
}

const ANGRIER = { ...GRUMPY, score: 4, last_violation_at: '2026-12-09T10:05:00Z' }

const renderShellAt = (path: string) => {
  const store = makeStore()
  store.dispatch(setToken('tok'))
  const root = createRootRoute({ component: AppShellController })
  const judge = createRoute({
    getParentRoute: () => root,
    path: '/judge',
    component: () => <p>Judge runs</p>,
  })
  const run = createRoute({
    getParentRoute: () => root,
    path: '/judge/$runId',
    component: () => <p>One run</p>,
  })
  const router = createRouter({
    routeTree: root.addChildren([judge, run]),
    history: createMemoryHistory({ initialEntries: [path] }),
  })
  render(
    <Provider store={store}>
      <RouterProvider router={router} />
    </Provider>
  )
  return store
}

describe('header bear', () => {
  it('sits in the header off the Overview and stomps when the anger rises', async () => {
    let anger = GRUMPY
    server.use(
      http.get('/api/projects', () => HttpResponse.json({ data: [] })),
      http.get('/api/agents', () => HttpResponse.json({ data: [] })),
      http.get('/api/anger', () => HttpResponse.json({ data: anger }))
    )
    const store = renderShellAt('/judge')

    const header = await screen.findByRole('region', { name: 'Header bear' })
    expect(await screen.findByText('Judge runs')).toBeInTheDocument()
    const bar = await within(header).findByRole('progressbar')
    expect(bar).toHaveAttribute('aria-valuenow', '25')
    expect(within(header).getByRole('img', { name: 'The bear is grumpy' })).toBeInTheDocument()

    // What the live stream's anger message does.
    anger = ANGRIER
    act(() => {
      store.dispatch(apiLogic.util.invalidateTags(['Anger']))
    })

    await waitFor(() => expect(bar).toHaveAttribute('aria-valuenow', '75'))
    const bear = within(header).getByRole('img', { name: 'The bear is furious' })
    expect(bear.closest('[data-reaction]')).toHaveAttribute('data-reaction', 'stomp')
  })
  it("shows only the open run's anger on a run page", async () => {
    const furious = {
      score: 20,
      level: 'furious',
      next: 0,
      last_violation_at: '2026-12-09T10:00:00Z',
    }
    const passed = { score: 0, level: 'calm', next: 1, last_pass_at: '2026-12-09T11:00:00Z' }
    server.use(
      http.get('/api/projects', () => HttpResponse.json({ data: [] })),
      http.get('/api/agents', () => HttpResponse.json({ data: [] })),
      http.get('/api/anger', () => HttpResponse.json({ data: furious })),
      http.get('/api/judge/runs/r1', () => HttpResponse.json({ data: { anger: passed } }))
    )
    renderShellAt('/judge/r1')

    const header = await screen.findByRole('region', { name: 'Header bear' })
    expect(await screen.findByText('One run')).toBeInTheDocument()
    expect(await within(header).findByRole('img', { name: 'The bear is calm' })).toBeInTheDocument()
    expect(
      within(header).queryByRole('img', { name: 'The bear is furious' })
    ).not.toBeInTheDocument()
  })
})
