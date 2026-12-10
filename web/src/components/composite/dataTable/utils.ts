import { ALIGN_CLASS, FIXED_WIDTH_CLASS, FLEX_WIDTH_CLASS } from './consts'
import type { ColumnSpec } from './types'

export const columnClassName = <Row>(column: ColumnSpec<Row>): string =>
  [
    column.flex ? FLEX_WIDTH_CLASS[column.width] : FIXED_WIDTH_CLASS[column.width],
    ALIGN_CLASS[column.align ?? 'left'],
  ].join(' ')
