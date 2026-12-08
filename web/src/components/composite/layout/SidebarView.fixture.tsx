import { FixtureRouter } from '@test/fixtureRouter'
import { SidebarView } from './SidebarView'
import type { SidebarItem } from './SidebarView'

const items: SidebarItem[] = [
  { id: 'overview', label: 'Overview', to: '/', exact: true },
  { id: 'skills', label: 'Skills', to: '/skills' },
  { id: 'events', label: 'Events', to: '/events' },
  { id: 'settings', label: 'Settings', to: '/settings' },
]

export default {
  OnSkills: (
    <FixtureRouter path="/skills">
      <div className="h-96">
        <SidebarView items={items} />
      </div>
    </FixtureRouter>
  ),
  OnOverview: (
    <FixtureRouter path="/">
      <div className="h-96">
        <SidebarView items={items} />
      </div>
    </FixtureRouter>
  ),
}
