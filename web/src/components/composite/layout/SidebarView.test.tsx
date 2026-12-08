import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { FixtureRouter } from '@test/fixtureRouter'
import { SidebarView } from './SidebarView'
import type { SidebarItem } from './SidebarView'

const items: SidebarItem[] = [
  { id: 'overview', label: 'Overview', to: '/', exact: true },
  { id: 'skills', label: 'Skills', to: '/skills' },
  { id: 'events', label: 'Events', to: '/events' },
]

const renderAt = (path: string) =>
  render(
    <FixtureRouter path={path}>
      <SidebarView items={items} />
    </FixtureRouter>
  )

describe('SidebarView', () => {
  it('marks only the current route as active', async () => {
    renderAt('/skills/go')

    expect(await screen.findByRole('link', { name: 'Skills' })).toHaveAttribute(
      'aria-current',
      'page'
    )
    expect(screen.getByRole('link', { name: 'Overview' })).not.toHaveAttribute('aria-current')
    expect(screen.getByRole('link', { name: 'Events' })).not.toHaveAttribute('aria-current')
  })

  it('marks the overview active only on the exact root', async () => {
    renderAt('/')

    expect(await screen.findByRole('link', { name: 'Overview' })).toHaveAttribute(
      'aria-current',
      'page'
    )
    expect(screen.getByRole('link', { name: 'Skills' })).not.toHaveAttribute('aria-current')
  })
})
