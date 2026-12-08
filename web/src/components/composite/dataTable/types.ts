import type { ReactNode } from 'react'

export type ColumnWidth = 'xs' | 'sm' | 'md' | 'lg' | 'xl'

export type ColumnSpec<Row> = {
  id: string
  header: string
  width: ColumnWidth
  // A flex column shares the remaining width evenly; its width is only a floor.
  flex?: boolean
  align?: 'left' | 'right'
  render: (row: Row) => ReactNode
}
