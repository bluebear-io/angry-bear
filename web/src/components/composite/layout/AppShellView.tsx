import type { ReactNode } from 'react'

export type AppShellViewProps = {
  sidebar: ReactNode
  children: ReactNode
}

export const AppShellView = ({ sidebar, children }: AppShellViewProps) => (
  <div className="bg-page-canvas flex min-h-screen">
    <aside className="sticky top-0 h-screen shrink-0">{sidebar}</aside>
    <main className="min-w-0 flex-1 p-6">{children}</main>
  </div>
)
