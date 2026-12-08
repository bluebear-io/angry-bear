import { SettingsView } from './SettingsView'
import type { SettingsViewProps } from './SettingsView'

const props: SettingsViewProps = {
  settings: { kind: 'ready', data: null },
  draft: { skillTtlMinutes: '30', stateTtlHours: '24', defaultAgent: '*' },
  level: 'project',
  projectRoot: '/work/angry-bear',
  checkoutPaths: ['/work/angry-bear', '/work/angry-bear-2'],
  agentOptions: ['*', 'claude', 'cursor'],
  canSave: true,
  saving: false,
  saved: false,
  saveError: undefined,
  checkoutError: undefined,
  onLevelChange: () => {},
  onDraftChange: () => {},
  onCheckoutChange: () => {},
  onSave: () => {},
}

export default {
  Project: <SettingsView {...props} />,
  SingleCheckout: <SettingsView {...props} checkoutPaths={['/work/angry-bear']} />,
  Global: <SettingsView {...props} level="global" />,
  InvalidNumber: (
    <SettingsView {...props} canSave={false} draft={{ ...props.draft, skillTtlMinutes: 'abc' }} />
  ),
  Saved: <SettingsView {...props} saved canSave={false} />,
  SaveFailed: <SettingsView {...props} saveError="saving settings: permission denied" />,
  Loading: <SettingsView {...props} settings={{ kind: 'loading' }} />,
  Error: <SettingsView {...props} settings={{ kind: 'error', message: 'Request failed (500)' }} />,
}
