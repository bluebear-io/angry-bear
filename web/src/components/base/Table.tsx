import type { ComponentProps } from 'react'
import { cn } from '@shared/utils/cn'
import {
  Table as ShadcnTable,
  TableHeader as ShadcnTableHeader,
  TableBody as ShadcnTableBody,
  TableFooter as ShadcnTableFooter,
  TableHead as ShadcnTableHead,
  TableRow as ShadcnTableRow,
  TableCell as ShadcnTableCell,
  TableCaption as ShadcnTableCaption,
} from '@shadcn/components/ui/table'

export type TableProps = ComponentProps<typeof ShadcnTable>
export function Table(props: TableProps) {
  return <ShadcnTable {...props} />
}

export type TableHeaderProps = ComponentProps<typeof ShadcnTableHeader>
export function TableHeader(props: TableHeaderProps) {
  return <ShadcnTableHeader {...props} />
}

export type TableBodyProps = ComponentProps<typeof ShadcnTableBody>
export function TableBody(props: TableBodyProps) {
  return <ShadcnTableBody {...props} />
}

export type TableFooterProps = ComponentProps<typeof ShadcnTableFooter>
export function TableFooter(props: TableFooterProps) {
  return <ShadcnTableFooter {...props} />
}

export type TableHeadProps = ComponentProps<typeof ShadcnTableHead>
export function TableHead(props: TableHeadProps) {
  return <ShadcnTableHead {...props} />
}

export type TableRowProps = ComponentProps<typeof ShadcnTableRow>
export function TableRow({ className, ...props }: TableRowProps) {
  return (
    <ShadcnTableRow
      className={cn(
        'hover:bg-hover dark:hover:bg-muted/50 has-aria-expanded:bg-[var(--table-row-hover-solid)] dark:has-aria-expanded:bg-muted/50 data-[state=selected]:bg-row-selected dark:data-[state=selected]:bg-muted',
        className
      )}
      {...props}
    />
  )
}

export type TableCellProps = ComponentProps<typeof ShadcnTableCell>
export function TableCell(props: TableCellProps) {
  return <ShadcnTableCell {...props} />
}

export type TableCaptionProps = ComponentProps<typeof ShadcnTableCaption>
export function TableCaption(props: TableCaptionProps) {
  return <ShadcnTableCaption {...props} />
}
