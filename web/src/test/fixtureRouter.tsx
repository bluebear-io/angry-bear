import { useState } from 'react'
import type { ReactNode } from 'react'
import {
  RouterProvider,
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
} from '@tanstack/react-router'

type FixtureRouterProps = {
  children: ReactNode
  path?: string
}

// A minimal in-memory router so components using Link render in tests and Cosmos.
export const FixtureRouter = ({ children, path = '/' }: FixtureRouterProps) => {
  const [router] = useState(() => {
    const root = createRootRoute({ component: () => <>{children}</> })
    const catchAll = createRoute({ getParentRoute: () => root, path: '$', component: () => null })
    const index = createRoute({ getParentRoute: () => root, path: '/', component: () => null })
    return createRouter({
      routeTree: root.addChildren([index, catchAll]),
      history: createMemoryHistory({ initialEntries: [path] }),
    })
  })
  return <RouterProvider router={router} />
}
