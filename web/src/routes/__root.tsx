import { createRootRoute } from '@tanstack/react-router'
import { AppShellController } from '@features/shell/AppShellController'
import { useLiveStream } from '@api/liveStream'

const RootLayout = () => {
  useLiveStream()
  return <AppShellController />
}

export const Route = createRootRoute({ component: RootLayout })
