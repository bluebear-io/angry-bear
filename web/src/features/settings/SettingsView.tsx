import { Button } from '@components/base/Button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@components/base/Card'
import { Input } from '@components/base/Input'
import { Label } from '@components/base/Label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@components/base/Select'
import { Switch } from '@components/base/Switch'
import { Text } from '@components/base/Text'
import { PageHeaderView } from '@components/composite/display/PageHeaderView'
import { QueryStateView } from '@components/composite/display/QueryStateView'
import { StateMessageView } from '@components/composite/display/StateMessageView'
import {
  DEFAULT_OPTION,
  JUDGE_LIST_FIELDS,
  JUDGE_NUMBER_FIELDS,
  JUDGE_SESSIONS,
  JUDGE_TEXT_FIELDS,
  SETTING_DESCRIPTIONS,
} from './consts'
import { isJudgeNumberValid } from './utils'
import type { ReactNode } from 'react'
import type { QueryState } from '@shared/utils/queryState'
import type { JudgeChoices, JudgeDraft, JudgeSession, SettingsDraft } from './types'

export type SettingsViewProps = {
  // Ready carries no data: the form edits `draft`.
  settings: QueryState<null>
  draft: SettingsDraft
  // The selection has no one settings file to write: the form only shows values.
  readOnly: boolean
  hint: string
  savedMessage: string
  agentOptions: string[]
  judgeChoices: JudgeChoices
  canSave: boolean
  saving: boolean
  saved: boolean
  saveError: string | undefined
  onDraftChange: (patch: Partial<Omit<SettingsDraft, 'judge'>>) => void
  onJudgeChange: (patch: Partial<JudgeDraft>) => void
  onSave: () => void
}

export const SettingsView = ({
  settings,
  draft,
  readOnly,
  hint,
  savedMessage,
  agentOptions,
  judgeChoices,
  canSave,
  saving,
  saved,
  saveError,
  onDraftChange,
  onJudgeChange,
  onSave,
}: SettingsViewProps) => {
  const judge = draft.judge

  const renderField = (id: string, label: string, description: string, control: ReactNode) => (
    <div className="flex flex-col gap-1">
      <Label htmlFor={id}>{label}</Label>
      {control}
      <Text variant="caption">{description}</Text>
    </div>
  )

  const renderNumberField = (
    id: string,
    label: string,
    description: string,
    value: string,
    field: 'skillTtlMinutes' | 'stateTtlHours'
  ) =>
    renderField(
      id,
      label,
      description,
      <Input
        id={id}
        inputMode="numeric"
        value={value}
        disabled={readOnly}
        aria-invalid={!/^\d+$/.test(value.trim())}
        onChange={(event) => onDraftChange({ [field]: event.target.value })}
      />
    )

  const renderHint = () => (
    <Text variant="bodySmall" color="muted">
      {hint}
    </Text>
  )

  const renderActions = () => (
    <div className="flex items-center gap-3">
      <Button disabled={!canSave || saving} onClick={onSave}>
        Save settings
      </Button>
      {saved && (
        <Text variant="bodySmall" color="muted" role="status">
          {savedMessage}
        </Text>
      )}
    </div>
  )

  const renderSwitchField = (
    id: string,
    label: string,
    description: string,
    checked: boolean,
    field: 'enabled' | 'requirePlan'
  ) => (
    <div className="flex flex-col gap-1">
      <div className="flex items-center gap-3">
        <Switch
          id={id}
          checked={checked}
          disabled={readOnly}
          onCheckedChange={(value) => onJudgeChange({ [field]: value })}
        />
        <Label htmlFor={id}>{label}</Label>
      </div>
      <Text variant="caption">{description}</Text>
    </div>
  )

  const modelName = (id: string) => judgeChoices.models.find((model) => model.id === id)?.name ?? id

  // A saved value no longer offered stays visible so the select never lies.
  const renderChoiceSelect = (
    id: string,
    value: string,
    defaultLabel: string,
    options: { value: string; label: string }[],
    onChange: (value: string) => void
  ) => {
    const shown =
      value === '' || options.some((option) => option.value === value)
        ? options
        : [...options, { value, label: value }]
    return (
      <Select
        value={value || DEFAULT_OPTION}
        disabled={readOnly}
        onValueChange={(next) => onChange(next === DEFAULT_OPTION ? '' : next)}
      >
        <SelectTrigger id={id} className="w-full">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={DEFAULT_OPTION}>{`${defaultLabel} (default)`}</SelectItem>
          {shown.map((option) => (
            <SelectItem key={option.value} value={option.value}>
              {option.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    )
  }

  const renderModelField = (session: JudgeSession, label: string, description: string) => {
    const field = session === 'checker' ? 'checkerModel' : 'parentModel'
    const id = `setting-judge-${session}-model`
    return renderField(
      id,
      `${label} model`,
      description,
      renderChoiceSelect(
        id,
        judge[field],
        modelName(judgeChoices.defaults[field]),
        judgeChoices.models.map((model) => ({ value: model.id, label: model.name })),
        (value) => onJudgeChange({ [field]: value })
      )
    )
  }

  const renderEffortField = (session: JudgeSession, label: string) => {
    const field = session === 'checker' ? 'checkerEffort' : 'parentEffort'
    const id = `setting-judge-${session}-effort`
    return renderField(
      id,
      `${label} effort`,
      `How hard the model thinks: ${judgeChoices.efforts.join(', ')}.`,
      renderChoiceSelect(
        id,
        judge[field],
        judgeChoices.defaults.effort,
        judgeChoices.efforts.map((effort) => ({ value: effort, label: effort })),
        (value) => onJudgeChange({ [field]: value })
      )
    )
  }

  const renderJudgeTextField = (
    id: string,
    label: string,
    description: string,
    placeholder: string,
    field: keyof Omit<JudgeDraft, 'enabled' | 'requirePlan'>,
    numeric: boolean
  ) =>
    renderField(
      id,
      label,
      description,
      <Input
        id={id}
        inputMode={numeric ? 'decimal' : undefined}
        value={judge[field]}
        placeholder={placeholder}
        disabled={readOnly}
        aria-invalid={numeric ? !isJudgeNumberValid(field, judge[field]) : undefined}
        onChange={(event) => onJudgeChange({ [field]: event.target.value })}
      />
    )

  const renderGeneralCard = () => (
    <Card>
      <CardHeader>
        <CardTitle>Configuration</CardTitle>
      </CardHeader>
      <CardContent className="flex max-w-xl flex-col gap-5">
        {renderHint()}
        {renderNumberField(
          'setting-skill-ttl',
          'Skill TTL (minutes)',
          SETTING_DESCRIPTIONS.skillTtlMinutes,
          draft.skillTtlMinutes,
          'skillTtlMinutes'
        )}
        {renderNumberField(
          'setting-state-ttl',
          'Session TTL (hours)',
          SETTING_DESCRIPTIONS.stateTtlHours,
          draft.stateTtlHours,
          'stateTtlHours'
        )}
        {renderField(
          'setting-default-agent',
          'Default agent',
          SETTING_DESCRIPTIONS.defaultAgent,
          <Select
            value={draft.defaultAgent}
            disabled={readOnly}
            onValueChange={(defaultAgent) => onDraftChange({ defaultAgent })}
          >
            <SelectTrigger id="setting-default-agent" className="w-full">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {agentOptions.map((agent) => (
                <SelectItem key={agent} value={agent}>
                  {agent}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        )}
      </CardContent>
    </Card>
  )

  const renderJudgeCard = () => (
    <Card role="region" aria-labelledby="settings-judge-title">
      <CardHeader>
        <CardTitle id="settings-judge-title">Judge</CardTitle>
        <CardDescription>
          The commit judge reviews each push against the skills that cover its files.
        </CardDescription>
      </CardHeader>
      <CardContent className="flex max-w-xl flex-col gap-5">
        {renderSwitchField(
          'setting-judge-enabled',
          'Judge on',
          'Review every push an agent makes.',
          judge.enabled,
          'enabled'
        )}
        {JUDGE_SESSIONS.map(({ session, label, description }) => (
          <div key={session} className="flex flex-col gap-3">
            {renderModelField(session, label, description)}
            {renderEffortField(session, label)}
          </div>
        ))}
        {JUDGE_NUMBER_FIELDS.map(({ field, label, placeholder, description }) => (
          <div key={field}>
            {renderJudgeTextField(
              `setting-judge-${field}`,
              label,
              description,
              placeholder,
              field,
              true
            )}
          </div>
        ))}
        {[...JUDGE_TEXT_FIELDS, ...JUDGE_LIST_FIELDS].map(
          ({ field, label, placeholder, description }) => (
            <div key={field}>
              {renderJudgeTextField(
                `setting-judge-${field}`,
                label,
                description,
                placeholder,
                field,
                false
              )}
            </div>
          )
        )}
        {renderSwitchField(
          'setting-judge-require-plan',
          'Require a plan',
          'Refuse code that no plan task covers.',
          judge.requirePlan,
          'requirePlan'
        )}
        <Text variant="caption">The skill map and severity policy are edited in config.json.</Text>
      </CardContent>
    </Card>
  )

  const renderForm = () => (
    <div className="flex flex-col gap-4">
      {renderGeneralCard()}
      {renderJudgeCard()}
      {saveError && <StateMessageView kind="error" message={saveError} />}
      {!readOnly && renderActions()}
    </div>
  )

  return (
    <div className="flex flex-col gap-4">
      <PageHeaderView
        title="Settings"
        description="Enforcement and commit judge settings for angry-bear."
      />
      <QueryStateView
        state={settings}
        loadingMessage="Loading settings..."
        emptyMessage="No settings."
        isEmpty={() => false}
      >
        {renderForm}
      </QueryStateView>
    </div>
  )
}
