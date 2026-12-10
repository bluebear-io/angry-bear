import { Outlet } from '@tanstack/react-router'
import { AppShellView } from '@components/composite/layout/AppShellView'
import { SidebarView } from '@components/composite/layout/SidebarView'
import { GlobalFilterBarController } from './GlobalFilterBarController'
import { SIDEBAR_ITEMS } from './consts'

export const AppShellController = () => (
  <AppShellView
    sidebar={<SidebarView items={SIDEBAR_ITEMS} />}
    filterBar={<GlobalFilterBarController />}
  >
    <Outlet />
  </AppShellView>
)
