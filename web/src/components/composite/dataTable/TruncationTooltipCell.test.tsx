import { fireEvent, render, screen } from '@testing-library/react'
import { Link } from '@tanstack/react-router'
import { afterEach, describe, expect, it } from 'vitest'
import { FixtureRouter } from '@test/fixtureRouter'
import { TruncationTooltipCell } from './TruncationTooltipCell'

const sizes = (scrollWidth: number, clientWidth: number) => {
  Object.defineProperty(HTMLElement.prototype, 'scrollWidth', {
    configurable: true,
    get: () => scrollWidth,
  })
  Object.defineProperty(HTMLElement.prototype, 'clientWidth', {
    configurable: true,
    get: () => clientWidth,
  })
}

afterEach(() => {
  Reflect.deleteProperty(HTMLElement.prototype, 'scrollWidth')
  Reflect.deleteProperty(HTMLElement.prototype, 'clientWidth')
})

const renderLink = (name: string) =>
  render(
    <FixtureRouter>
      <TruncationTooltipCell content={name} asChild>
        <Link to="/skills">{name}</Link>
      </TruncationTooltipCell>
    </FixtureRouter>
  )

describe('TruncationTooltipCell around a link', () => {
  it('shows the full name as a tooltip only when the link is clipped', async () => {
    const name = 'a-skill-with-an-extremely-long-name-that-has-to-be-clipped'
    renderLink(name)
    const link = await screen.findByRole('link', { name })
    expect(link).toHaveClass('truncate')

    sizes(600, 100)
    fireEvent.mouseEnter(link)
    expect(link).toHaveAttribute('title', name)
  })

  it('shows no tooltip when the name fits', async () => {
    renderLink('go')
    const link = await screen.findByRole('link', { name: 'go' })

    sizes(40, 100)
    fireEvent.mouseEnter(link)
    expect(link).not.toHaveAttribute('title')
  })
})
