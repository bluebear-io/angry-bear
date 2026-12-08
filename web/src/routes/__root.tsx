import { createRootRoute, Outlet } from '@tanstack/react-router'
import { Heading } from '@components/base/Heading'
import { useLiveStream } from '@api/liveStream'

const RootLayout = () => {
  useLiveStream()
  return (
    <div className="bg-page-canvas flex min-h-screen flex-col">
      <header className="border-border flex items-center border-b px-6 py-3">
        <Heading variant="h4" as="p">
          angry-bear
        </Heading>
      </header>
      <main className="flex-1 p-6">
        <Outlet />
      </main>
    </div>
  )
}

export const Route = createRootRoute({ component: RootLayout })
