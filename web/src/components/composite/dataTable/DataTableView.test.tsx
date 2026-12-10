import { fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { DataTableView } from './DataTableView'
import { TruncationTooltipCell } from './TruncationTooltipCell'
import type { ColumnSpec } from './types'

type Row = { id: string; skill: string; path: string }

const LONGEST_PATH = `services/${'deeply-nested-directory/'.repeat(8)}generated/very_long_component_name.test.tsx`

const rows: Row[] = Array.from({ length: 500 }, (_, index) => ({
  id: `row-${index}`,
  skill: `skill-${index}`,
  path: index === 499 ? LONGEST_PATH : `src/file-${index}.ts`,
}))

const columns: ColumnSpec<Row>[] = [
  { id: 'skill', header: 'Skill', width: 'md', render: (row) => row.skill },
  {
    id: 'path',
    header: 'Path',
    width: 'lg',
    flex: true,
    render: (row) => <TruncationTooltipCell content={row.path} />,
  },
]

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

describe('DataTableView', () => {
  it('renders 500 rows and truncates the longest path behind a tooltip that only appears when clipped', () => {
    render(<DataTableView columns={columns} rows={rows} getRowKey={(row) => row.id} />)

    expect(screen.getAllByRole('row')).toHaveLength(501)
    const longest = screen.getByText(LONGEST_PATH)
    expect(longest).toHaveClass('truncate')

    sizes(900, 200)
    fireEvent.mouseEnter(longest)
    expect(longest).toHaveAttribute('title', LONGEST_PATH)

    const short = screen.getByText('src/file-0.ts')
    sizes(100, 100)
    fireEvent.mouseEnter(short)
    expect(short).not.toHaveAttribute('title')
  })

  it('keeps the row actions in a fixed sticky column', () => {
    render(
      <DataTableView
        columns={columns}
        rows={rows.slice(0, 2)}
        getRowKey={(row) => row.id}
        renderRowActions={(row) => <span>act-{row.id}</span>}
      />
    )

    const cell = screen.getByText('act-row-0').closest('td')
    expect(cell).toHaveClass('sticky', 'right-0', 'w-20')
    const header = within(screen.getAllByRole('row')[0]).getAllByRole('columnheader')
    expect(header).toHaveLength(3)
  })
})
