import { Text } from '@components/base/Text'
import { FixtureRouter } from '@test/fixtureRouter'
import { AppShellView } from './AppShellView'
import { SidebarView } from './SidebarView'

export default {
  Default: (
    <FixtureRouter path="/skills">
      <AppShellView
        sidebar={
          <SidebarView
            items={[
              { id: 'overview', label: 'Overview', to: '/', exact: true },
              { id: 'skills', label: 'Skills', to: '/skills' },
            ]}
          />
        }
        filterBar={<Text variant="caption">Filter bar</Text>}
      >
        <Text>Page content</Text>
      </AppShellView>
    </FixtureRouter>
  ),
}
