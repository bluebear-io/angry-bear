import { fireEvent, render, screen, within } from '@testing-library/react'
import {
  Outlet,
  RouterProvider,
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
} from '@tanstack/react-router'
import { http, HttpResponse } from 'msw'
import { Provider } from 'react-redux'
import { describe, expect, it, vi } from 'vitest'
import { makeStore } from '@store/store'
import { setProjects } from '@store/filters/filtersSlice'
import { FixtureRouter } from '@test/fixtureRouter'
import { rawProject } from '@test/payloads'
import { server } from '@test/server'
import { SkillsController } from './SkillsController'

const rawSkill = (name: string, project: string, checks: string[] = []) => ({
  name,
  description: `${name} standards`,
  project,
  checks,
  loaded_by: [],
})

const serveSkills = (requested: string[][]) =>
  server.use(
    http.get('/api/projects', () =>
      HttpResponse.json({ data: [rawProject('k1', 'acme'), rawProject('k2', 'tools')] })
    ),
    http.get('/api/skills', ({ request }) => {
      const projects = new URL(request.url).searchParams.getAll('project')
      requested.push(projects)
      const groups = [
        {
          project: 'k1',
          name: 'acme',
          skills: [rawSkill('go', 'k1', ['**/*.go', 'go.mod']), rawSkill('docs', 'global')],
        },
        {
          project: 'k2',
          name: 'tools',
          skills: [rawSkill('ts', 'k2'), rawSkill('docs', 'global', ['docs/**'])],
        },
      ]
      return HttpResponse.json({
        data: groups.filter((group) => projects.length === 0 || projects.includes(group.project)),
      })
    })
  )

const renderSkills = (store = makeStore()) =>
  render(
    <Provider store={store}>
      <FixtureRouter path="/skills">
        <SkillsController />
      </FixtureRouter>
    </Provider>
  )

const rowOf = (name: string) => screen.getByRole('link', { name }).closest('tr') as HTMLElement

describe('SkillsController', () => {
  it('lists every skill in one table with its project and checked files', async () => {
    serveSkills([])
    renderSkills()

    await screen.findByRole('link', { name: 'go' })
    expect(screen.getAllByRole('table')).toHaveLength(1)
    expect(screen.getByRole('columnheader', { name: 'Project' })).toBeInTheDocument()
    expect(within(rowOf('go')).getByText('acme')).toBeInTheDocument()
    expect(rowOf('go')).toHaveTextContent('**/*.go')
    expect(rowOf('go')).toHaveTextContent('go.mod')
    expect(within(rowOf('ts')).getByText('tools')).toBeInTheDocument()
    expect(screen.getAllByRole('link', { name: 'docs' })).toHaveLength(1)
    expect(within(rowOf('docs')).getByText('global')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'go' })).toHaveAttribute(
      'href',
      '/skills/go?project=k1'
    )
  })

  it('keeps the rows of two projects with the same name apart', async () => {
    const error = vi.spyOn(console, 'error').mockImplementation(() => undefined)
    server.use(
      http.get('/api/projects', () =>
        HttpResponse.json({ data: [rawProject('k1', 'acme'), rawProject('k3', 'acme')] })
      ),
      http.get('/api/skills', () =>
        HttpResponse.json({
          data: [
            { project: 'k1', name: 'acme', skills: [rawSkill('go', 'k1', ['a/**'])] },
            { project: 'k3', name: 'acme', skills: [rawSkill('go', 'k3', ['b/**'])] },
          ],
        })
      )
    )
    renderSkills()

    expect(await screen.findAllByRole('link', { name: 'go' })).toHaveLength(2)
    const duplicateKey = error.mock.calls.some((call) => String(call[0]).includes('same key'))
    error.mockRestore()
    expect(duplicateKey).toBe(false)
  })

  it('asks for the skills of the projects the global filter selects', async () => {
    const requested: string[][] = []
    serveSkills(requested)
    const store = makeStore()
    store.dispatch(setProjects(['k2']))
    renderSkills(store)

    await screen.findByRole('link', { name: 'ts' })
    expect(requested.at(-1)).toEqual(['k2'])
    expect(screen.queryByRole('link', { name: 'go' })).not.toBeInTheDocument()
  })

  it('opens the skill page from anywhere in its row', async () => {
    serveSkills([])
    const root = createRootRoute({ component: Outlet })
    const skillsRoute = createRoute({
      getParentRoute: () => root,
      path: '/skills',
      component: SkillsController,
    })
    const skillRoute = createRoute({
      getParentRoute: () => root,
      path: '/skills/$name',
      component: () => <p>Skill page</p>,
    })
    const router = createRouter({
      routeTree: root.addChildren([skillsRoute, skillRoute]),
      history: createMemoryHistory({ initialEntries: ['/skills'] }),
    })
    render(
      <Provider store={makeStore()}>
        <RouterProvider router={router} />
      </Provider>
    )

    await screen.findByRole('link', { name: 'ts' })
    fireEvent.click(within(rowOf('ts')).getByText('tools'))

    expect(await screen.findByText('Skill page')).toBeInTheDocument()
    expect(router.state.location.href).toBe('/skills/ts?project=k2')
  })
})
