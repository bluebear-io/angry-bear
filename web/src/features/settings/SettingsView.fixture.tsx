import { SettingsView } from './SettingsView'
import { judgeDraftFromConfig } from './utils'
import type { SettingsViewProps } from './SettingsView'

const props: SettingsViewProps = {
  settings: { kind: 'ready', data: null },
  draft: {
    skillTtlMinutes: '30',
    stateTtlHours: '24',
    defaultAgent: '*',
    judge: judgeDraftFromConfig(undefined),
  },
  readOnly: false,
  hint: 'These values override the machine defaults for angry-bear only.',
  savedMessage: 'Saved the settings of angry-bear.',
  agentOptions: ['*', 'claude', 'cursor'],
  judgeChoices: {
    models: [
      { id: 'claude-opus-5-5', name: 'Opus 5.5' },
      { id: 'claude-sonnet-5-5', name: 'Sonnet 5.5' },
      { id: 'claude-haiku-5-5', name: 'Haiku 5.5' },
      { id: 'claude-fable-5-2', name: 'Fable 5.2' },
    ],
    efforts: ['low', 'medium', 'high', 'xhigh', 'max'],
    defaults: { checkerModel: 'claude-opus-5-5', parentModel: 'claude-opus-5-5', effort: 'medium' },
  },
  canSave: true,
  saving: false,
  saved: false,
  saveError: undefined,
  onDraftChange: () => {},
  onJudgeChange: () => {},
  onSave: () => {},
}

export default {
  Project: <SettingsView {...props} />,
  Global: (
    <SettingsView
      {...props}
      hint="These are the machine defaults. Every project uses them unless it overrides a value."
      savedMessage="Saved the machine defaults."
    />
  ),
  SeveralProjects: (
    <SettingsView
      {...props}
      readOnly
      canSave={false}
      hint="Pick one project to edit its settings, or clear the project filter to edit the machine defaults."
    />
  ),
  InvalidNumber: (
    <SettingsView {...props} canSave={false} draft={{ ...props.draft, skillTtlMinutes: 'abc' }} />
  ),
  JudgeConfigured: (
    <SettingsView
      {...props}
      draft={{
        ...props.draft,
        judge: judgeDraftFromConfig({
          enabled: true,
          checkerModel: 'claude-sonnet-5-5',
          checkerEffort: 'low',
          parentEffort: 'high',
          maxCheckers: 8,
          maxUsd: 2.5,
          planPaths: ['docs/plans/*.md'],
          requirePlan: true,
        }),
      }}
    />
  ),
  InvalidJudgeLimit: (
    <SettingsView
      {...props}
      canSave={false}
      draft={{ ...props.draft, judge: { ...props.draft.judge, concurrency: '2.5' } }}
    />
  ),
  Saved: <SettingsView {...props} saved canSave={false} />,
  SaveFailed: <SettingsView {...props} saveError="saving settings: permission denied" />,
  Loading: <SettingsView {...props} settings={{ kind: 'loading' }} />,
  Error: <SettingsView {...props} settings={{ kind: 'error', message: 'Request failed (500)' }} />,
}
