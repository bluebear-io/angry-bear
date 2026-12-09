import { ALL_FILTER_VALUE } from '@components/composite/controls/inputs/consts'
import { AgentBadgesView } from './AgentBadgesView'
import { GlobalFilterBarView } from './GlobalFilterBarView'
import { HeaderBearView } from './HeaderBearView'

const projects = [
  { value: 'github.com/bluebear-io/blueden', label: 'bluebear-io/blueden' },
  { value: 'github.com/bluebear-io/handler', label: 'bluebear-io/handler' },
  {
    value: 'github.com/orr-levinger/talk-to-me',
    label: 'orr-levinger/talk-to-me (skipped)',
    disabled: true,
  },
]

const agents = [
  { value: 'claude', label: 'Claude' },
  { value: 'cursor', label: 'Cursor' },
]

const badges = (
  <AgentBadgesView
    badges={[
      { agent: 'claude', label: 'Claude live', status: 'live' },
      { agent: 'cursor', label: 'Cursor idle 9h', status: 'idle' },
    ]}
  />
)

const noop = () => {}

const bear = (
  <HeaderBearView
    anger={{ score: 3, level: 'grumpy', next: 5 }}
    reaction={null}
    onReactionEnd={noop}
  />
)

export default {
  Everything: (
    <GlobalFilterBarView
      project={ALL_FILTER_VALUE}
      projectOptions={projects}
      agent={ALL_FILTER_VALUE}
      agentOptions={agents}
      range="24h"
      badges={badges}
      bear={bear}
      errorMessage={undefined}
      onProjectChange={noop}
      onAgentChange={noop}
      onRangeChange={noop}
    />
  ),
  OneProject: (
    <GlobalFilterBarView
      project="github.com/bluebear-io/blueden"
      projectOptions={projects}
      agent="claude"
      agentOptions={agents}
      range="7d"
      badges={badges}
      bear={bear}
      errorMessage={undefined}
      onProjectChange={noop}
      onAgentChange={noop}
      onRangeChange={noop}
    />
  ),
  Failed: (
    <GlobalFilterBarView
      project={ALL_FILTER_VALUE}
      projectOptions={[]}
      agent={ALL_FILTER_VALUE}
      agentOptions={[]}
      range="24h"
      badges={null}
      bear={null}
      errorMessage="listing projects: permission denied"
      onProjectChange={noop}
      onAgentChange={noop}
      onRangeChange={noop}
    />
  ),
}
