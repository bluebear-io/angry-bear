import { AgentBadgesView } from './AgentBadgesView'

export default {
  Default: (
    <AgentBadgesView
      badges={[
        { agent: 'claude', label: 'Claude live', status: 'live' },
        { agent: 'cursor', label: 'Cursor idle 9h', status: 'idle' },
      ]}
    />
  ),
  NotInstalled: (
    <AgentBadgesView
      badges={[
        { agent: 'claude', label: 'Claude live', status: 'live' },
        { agent: 'cursor', label: 'Cursor not installed', status: 'missing' },
      ]}
    />
  ),
}
