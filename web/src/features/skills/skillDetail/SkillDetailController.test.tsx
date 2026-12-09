import { render, screen } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { Provider } from 'react-redux'
import { describe, expect, it } from 'vitest'
import { makeStore } from '@store/store'
import { FixtureRouter } from '@test/fixtureRouter'
import { rawProject } from '@test/payloads'
import { server } from '@test/server'
import { SkillDetailController } from './SkillDetailController'

const MARKDOWN = [
  '# Go rules',
  '',
  'Wrap every error.',
  '',
  '```go',
  'return fmt.Errorf("loading: %w", err)',
  '```',
  '',
  '| Rule | Why |',
  '| --- | --- |',
  '| wrap | context |',
  '',
  '<script>window.injected = true</script>',
  '',
].join('\n')

const serveContent = (project: string) =>
  server.use(
    http.get('/api/projects', () =>
      HttpResponse.json({ data: [rawProject('acme/widgets', 'acme')] })
    ),
    http.get('/api/skills/:name/content', ({ params, request }) =>
      params.name === 'go' && new URL(request.url).searchParams.get('project') === 'acme/widgets'
        ? HttpResponse.json({
            name: 'go',
            description: 'Go standards',
            project,
            markdown: MARKDOWN,
          })
        : HttpResponse.json({ error: 'no such skill' }, { status: 404 })
    )
  )

const renderDetail = () =>
  render(
    <Provider store={makeStore()}>
      <FixtureRouter path="/skills/go">
        <SkillDetailController name="go" project="acme/widgets" />
      </FixtureRouter>
    </Provider>
  )

describe('SkillDetailController', () => {
  it('renders the skill file as formatted markdown with its project', async () => {
    serveContent('acme/widgets')
    renderDetail()

    expect(await screen.findByRole('heading', { name: 'Go rules' })).toBeInTheDocument()
    expect(screen.getByText('return fmt.Errorf("loading: %w", err)').closest('pre')).not.toBeNull()
    expect(screen.getByRole('table')).toHaveTextContent('wrap')
    expect(screen.getByText('Go standards')).toBeInTheDocument()
    expect(screen.getByText('acme')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Edit checks on the project page' })).toHaveAttribute(
      'href',
      `/projects/${encodeURIComponent('acme/widgets')}`
    )
    expect(screen.queryByRole('button', { name: /rule/i })).not.toBeInTheDocument()
  })

  it('does not render raw HTML from the skill file', async () => {
    serveContent('acme/widgets')
    const { container } = renderDetail()

    await screen.findByRole('heading', { name: 'Go rules' })
    expect(container.querySelector('script')).toBeNull()
    expect((window as { injected?: boolean }).injected).toBeUndefined()
  })

  it('names a user-level skill global', async () => {
    serveContent('global')
    renderDetail()

    await screen.findByRole('heading', { name: 'Go rules' })
    expect(screen.getByText('global')).toBeInTheDocument()
    expect(screen.queryByText('acme')).not.toBeInTheDocument()
  })
})
