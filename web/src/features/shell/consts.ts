import type { SidebarItem } from '@components/composite/layout/SidebarView'

export const SIDEBAR_ITEMS: SidebarItem[] = [
  { id: 'overview', label: 'Overview', to: '/', exact: true },
  { id: 'skills', label: 'Skills', to: '/skills' },
  { id: 'events', label: 'Events', to: '/events' },
  { id: 'judge', label: 'Judge', to: '/judge' },
  { id: 'settings', label: 'Settings', to: '/settings' },
]
