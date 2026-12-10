import { FixtureRouter } from '@test/fixtureRouter'
import { AngryBearView } from '@components/composite/display/angryBear'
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
  WithBear: (
    <FixtureRouter path="/">
      <div className="h-96">
        <SidebarView
          items={items}
          brand={
            <AngryBearView level="grumpy" reaction={null} size="sm" onReactionEnd={() => {}} />
          }
        />
      </div>
    </FixtureRouter>
  ),
}
