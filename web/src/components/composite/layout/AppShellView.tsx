import type { ReactNode } from 'react'

export type AppShellViewProps = {
  sidebar: ReactNode
  filterBar: ReactNode
  children: ReactNode
}

export const AppShellView = ({ sidebar, filterBar, children }: AppShellViewProps) => (
  <div className="bg-page-canvas flex min-h-screen">
    <aside className="sticky top-0 h-screen shrink-0">{sidebar}</aside>
    <div className="flex min-w-0 flex-1 flex-col">
      <div className="sticky top-0 z-10">{filterBar}</div>
      <main className="min-w-0 flex-1 p-6">{children}</main>
    </div>
  </div>
)
