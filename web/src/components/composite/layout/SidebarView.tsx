import type { ReactNode } from 'react'
import { Link } from '@tanstack/react-router'
import { Heading } from '@components/base/Heading'
import { cn } from '@shared/utils/cn'

export type SidebarRoute = '/' | '/skills' | '/events' | '/judge' | '/settings'

export type SidebarItem = {
  id: string
  label: string
  to: SidebarRoute
  exact?: boolean
}

export type SidebarViewProps = {
  items: SidebarItem[]
  footer?: ReactNode
}

const ITEM_CLASS =
  'text-muted-foreground hover:bg-hover hover:text-foreground block rounded-md px-3 py-2 text-sm font-medium'
const ACTIVE_ITEM_CLASS = 'bg-row-selected text-foreground'

export const SidebarView = ({ items, footer }: SidebarViewProps) => {
  const renderItem = (item: SidebarItem) => (
    <li key={item.id}>
      <Link
        to={item.to}
        activeOptions={{ exact: item.exact ?? false }}
        className={ITEM_CLASS}
        activeProps={{ className: cn(ITEM_CLASS, ACTIVE_ITEM_CLASS), 'aria-current': 'page' }}
      >
        {item.label}
      </Link>
    </li>
  )

  return (
    <nav aria-label="Main" className="border-border flex h-full w-60 flex-col border-r p-4">
      <Heading variant="h4" as="p" className="px-3 pb-4">
        angry-bear
      </Heading>
      <ul className="flex flex-1 flex-col gap-1">{items.map(renderItem)}</ul>
      {footer}
    </nav>
  )
}
