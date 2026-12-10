import { render, screen, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { Provider } from 'react-redux'
import { describe, expect, it } from 'vitest'
import { makeStore } from '@store/store'
import { rawProject } from '@test/payloads'
import { FixtureRouter } from '@test/fixtureRouter'
import { server } from '@test/server'
import { OverviewController } from './OverviewController'

const rawLoad = (minute: number) => ({
  at: `2026-12-10T09:${String(minute).padStart(2, '0')}:00Z`,
  time: `09:${String(minute).padStart(2, '0')}`,
  action: 'LOAD',
  project: 'bluebear-io/blueden',
  key: 'k1',
  session: 's1',
  agent: 'claude',
  tool: '—',
  skill: `skill-${minute}`,
  path: '',
  is_block: false,
  is_load: true,
  is_expire: false,
})

describe('OverviewController', () => {
  it('lists the newest events first, with the repo and agent of each', async () => {
    // The server sends events newest first: minute 11 down to minute 0.
    const newestFirst = Array.from({ length: 12 }, (_, i) => rawLoad(11 - i))
    server.use(
      http.get('/api/projects', () => HttpResponse.json({ data: [rawProject('k1', 'blueden')] })),
      http.get('/api/agents', () => HttpResponse.json({ data: [] })),
      http.get('/api/judge/runs', () => HttpResponse.json({ data: [] })),
      http.get('/api/anger', () =>
        HttpResponse.json({ data: { score: 0, level: 'calm', next: 1 } })
      ),
      http.get('/api/events', () => HttpResponse.json({ data: newestFirst }))
    )
    render(
      <Provider store={makeStore()}>
        <FixtureRouter>
          <OverviewController />
        </FixtureRouter>
      </Provider>
    )

    await screen.findByText('skill-11')
    const rows = screen.getAllByRole('row').slice(1)
    expect(rows).toHaveLength(10)
    expect(within(rows[0]).getByText('skill-11')).toBeInTheDocument()
    expect(within(rows[9]).getByText('skill-2')).toBeInTheDocument()
    expect(within(rows[0]).getByText('bluebear-io/blueden')).toBeInTheDocument()
    expect(within(rows[0]).getByText('claude')).toBeInTheDocument()
    expect(within(rows[0]).getByText('Skill loaded')).toBeInTheDocument()
  })

  it('shows the latest run in local time, with its overridden violations and root-only judge', async () => {
    const started = '2026-12-09T10:50:55Z'
    server.use(
      http.get('/api/projects', () => HttpResponse.json({ data: [rawProject('k1', 'blueden')] })),
      http.get('/api/agents', () => HttpResponse.json({ data: [] })),
      http.get('/api/events', () => HttpResponse.json({ data: [rawLoad(5)] })),
      http.get('/api/anger', () =>
        HttpResponse.json({ data: { score: 0, level: 'calm', next: 1 } })
      ),
      http.get('/api/judge/runs', () =>
        HttpResponse.json({
          data: [
            {
              id: 'r1',
              top: '/repo',
              branch: 'feature/x',
              session: 's1',
              started,
              checkers: null,
              root_only: true,
              project: 'blueden',
              summary: {
                status: 'overridden',
                refused: false,
                blocking: 0,
                warnings: 0,
                total_cost: 0,
                overridden: 8,
              },
            },
          ],
        })
      )
    )
    render(
      <Provider store={makeStore()}>
        <FixtureRouter>
          <OverviewController />
        </FixtureRouter>
      </Provider>
    )

    const line = await screen.findByText(/^Started/)
    expect(line).toHaveTextContent(`Started ${new Date(started).toLocaleString()}`)
    expect(line).toHaveTextContent('root judge only')
    expect(line).toHaveTextContent('8 violations')
    const eventAt = new Date('2026-12-10T09:05:00Z').toLocaleString(undefined, {
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    })
    expect(screen.getByText(eventAt)).toBeInTheDocument()
  })
})
