import { Outlet } from '@tanstack/react-router'
import { AppShellView } from '@components/composite/layout/AppShellView'
import { SidebarView } from '@components/composite/layout/SidebarView'
import { GlobalFilterBarController } from './GlobalFilterBarController'
import { HeaderBearController } from './HeaderBearController'
import { SIDEBAR_ITEMS } from './consts'

export const AppShellController = () => (
  <AppShellView
    sidebar={<SidebarView items={SIDEBAR_ITEMS} brand={<HeaderBearController />} />}
    filterBar={<GlobalFilterBarController />}
  >
    <Outlet />
  </AppShellView>
)
