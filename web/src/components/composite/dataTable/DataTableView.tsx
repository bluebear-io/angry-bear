import type { ReactNode } from 'react'
import { Text } from '@components/base/Text'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@components/base/Table'
import { cn } from '@shared/utils/cn'
import { ACTIONS_COLUMN_CLASS, FLEX_WIDTH_CLASS } from './consts'
import { columnClassName } from './utils'
import type { ColumnSpec } from './types'

export type DataTableViewProps<Row> = {
  columns: ColumnSpec<Row>[]
  rows: Row[]
  getRowKey: (row: Row, index: number) => string
  renderRowActions?: (row: Row) => ReactNode
  rowClassName?: (row: Row) => string | undefined
  actionsHeader?: string
}

export const DataTableView = <Row,>({
  columns,
  rows,
  getRowKey,
  renderRowActions,
  rowClassName,
  actionsHeader = 'Actions',
}: DataTableViewProps<Row>) => {
  const renderHeader = () => (
    <TableHeader>
      <TableRow>
        {columns.map((column) => (
          <TableHead key={column.id} className={columnClassName(column)}>
            {column.flex ? (
              <div className={FLEX_WIDTH_CLASS[column.width]}>{column.header}</div>
            ) : (
              column.header
            )}
          </TableHead>
        ))}
        {renderRowActions && (
          <TableHead className={cn(ACTIONS_COLUMN_CLASS, 'text-right')}>
            <Text as="span" className="sr-only">
              {actionsHeader}
            </Text>
          </TableHead>
        )}
      </TableRow>
    </TableHeader>
  )

  const renderRow = (row: Row, index: number) => (
    <TableRow key={getRowKey(row, index)} className={rowClassName?.(row)}>
      {columns.map((column) => (
        <TableCell key={column.id} className={cn(columnClassName(column), 'overflow-hidden')}>
          {column.render(row)}
        </TableCell>
      ))}
      {renderRowActions && (
        <TableCell className={cn(ACTIONS_COLUMN_CLASS, 'text-right')}>
          <div className="flex justify-end gap-1">{renderRowActions(row)}</div>
        </TableCell>
      )}
    </TableRow>
  )

  return (
    // A fixed layout ignores a cell's min-width, so a flex column's floor sits in
    // its header's content, which min-w-max counts: a narrow table scrolls
    // sideways instead of squeezing the flex column to nothing.
    <Table className="min-w-max table-fixed">
      {renderHeader()}
      <TableBody>{rows.map(renderRow)}</TableBody>
    </Table>
  )
}
