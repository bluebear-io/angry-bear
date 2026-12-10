import type { TimeRange } from '@api/apiTypes'
import type { SidebarItem } from '@components/composite/layout/SidebarView'

export const SIDEBAR_ITEMS: SidebarItem[] = [
  { id: 'overview', label: 'Overview', to: '/', exact: true },
  { id: 'skills', label: 'Skills', to: '/skills' },
  { id: 'events', label: 'Events', to: '/events' },
  { id: 'judge', label: 'Judge', to: '/judge' },
  { id: 'projects', label: 'Projects', to: '/projects' },
  { id: 'settings', label: 'Settings', to: '/settings' },
]

export const RANGE_OPTIONS = [
  { value: '24h', label: 'Last 24 hours' },
  { value: '7d', label: 'Last 7 days' },
] as const satisfies readonly { value: TimeRange; label: string }[]

export const AGENTS_POLL_MS = 60_000
