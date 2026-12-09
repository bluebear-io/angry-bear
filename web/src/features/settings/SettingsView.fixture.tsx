import { SettingsView } from './SettingsView'
import type { SettingsViewProps } from './SettingsView'

const props: SettingsViewProps = {
  settings: { kind: 'ready', data: null },
  draft: { skillTtlMinutes: '30', stateTtlHours: '24', defaultAgent: '*' },
  level: 'project',
  agentOptions: ['*', 'claude', 'cursor'],
  canSave: true,
  saving: false,
  saved: false,
  saveError: undefined,
  onDraftChange: () => {},
  onSave: () => {},
}

export default {
  Project: <SettingsView {...props} />,
  Global: <SettingsView {...props} level="global" />,
  NotEditable: <SettingsView {...props} level="none" canSave={false} />,
  InvalidNumber: (
    <SettingsView {...props} canSave={false} draft={{ ...props.draft, skillTtlMinutes: 'abc' }} />
  ),
  Saved: <SettingsView {...props} saved canSave={false} />,
  SaveFailed: <SettingsView {...props} saveError="saving settings: permission denied" />,
  Loading: <SettingsView {...props} settings={{ kind: 'loading' }} />,
  Error: <SettingsView {...props} settings={{ kind: 'error', message: 'Request failed (500)' }} />,
}
