import { render, screen, waitFor, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { Provider } from 'react-redux'
import { describe, expect, it } from 'vitest'
import { makeStore } from '@store/store'
import { setProjects } from '@store/filters/filtersSlice'
import { rawProject } from '@test/payloads'
import { server } from '@test/server'
import { EventsController } from './EventsController'

const rawEvent = (project: string, key: string, tool: string) => ({
  time: '10:42:07',
  action: 'ALLOW',
  project,
  key,
  session: 's1',
  agent: 'claude',
  tool,
  skill: 'go',
  path: 'main.go',
  is_block: false,
  is_load: false,
  is_expire: false,
})

describe('EventsController', () => {
  it('filters by action, session, tool and skill only, and shows each row’s project', async () => {
    server.use(
      http.get('/api/projects', () =>
        HttpResponse.json({ data: [rawProject('k1', 'acme'), rawProject('k2', 'tools')] })
      ),
      http.get('/api/events', () =>
        HttpResponse.json({
          data: [rawEvent('acme', 'k1', 'Edit'), rawEvent('tools', 'k2', 'Write')],
        })
      )
    )
    render(
      <Provider store={makeStore()}>
        <EventsController />
      </Provider>
    )

    const acmeRow = await screen.findByRole('row', { name: /acme/ })
    expect(within(acmeRow).getByText('Edit')).toBeInTheDocument()
    expect(screen.getByRole('row', { name: /tools/ })).toBeInTheDocument()
    for (const label of ['Action', 'Session', 'Tool', 'Skill'])
      expect(screen.getByLabelText(label)).toBeInTheDocument()
    expect(screen.queryByLabelText('Project')).not.toBeInTheDocument()
    expect(screen.queryByLabelText('Agent')).not.toBeInTheDocument()
  })

  it('refetches with the project the global filter selects', async () => {
    const requested: string[][] = []
    server.use(
      http.get('/api/projects', () =>
        HttpResponse.json({ data: [rawProject('k1', 'acme'), rawProject('k2', 'tools')] })
      ),
      http.get('/api/events', ({ request }) => {
        requested.push(new URL(request.url).searchParams.getAll('project'))
        return HttpResponse.json({ data: [] })
      })
    )
    const store = makeStore()
    render(
      <Provider store={store}>
        <EventsController />
      </Provider>
    )
    await waitFor(() => expect(requested).toEqual([[]]))

    store.dispatch(setProjects(['k2']))

    await waitFor(() => expect(requested).toContainEqual(['k2']))
  })
})
