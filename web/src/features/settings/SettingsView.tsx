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
  DEFAULT_JUDGE_EFFORT,
  DEFAULT_JUDGE_MODEL,
  DEFAULT_OPTION,
  JUDGE_EFFORTS,
  JUDGE_LIST_FIELDS,
  JUDGE_NUMBER_FIELDS,
  JUDGE_SESSIONS,
  JUDGE_TEXT_FIELDS,
  MODEL_ALIASES,
  SETTING_DESCRIPTIONS,
} from './consts'
import { isJudgeNumberValid } from './utils'
import type { ReactNode } from 'react'
import type { QueryState } from '@shared/utils/queryState'
import type { JudgeDraft, JudgeSession, SettingsDraft } from './types'

export type SettingsViewProps = {
  // Ready carries no data: the form edits `draft`.
  settings: QueryState<null>
  draft: SettingsDraft
  // The selection has no one settings file to write: the form only shows values.
  readOnly: boolean
  hint: string
  savedMessage: string
  agentOptions: string[]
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

  const renderModelField = (session: JudgeSession, label: string, description: string) => {
    const field = session === 'checker' ? 'checkerModel' : 'parentModel'
    const id = `setting-judge-${session}-model`
    return renderField(
      id,
      `${label} model`,
      description,
      <div className="flex flex-wrap items-center gap-2">
        <Input
          id={id}
          className="min-w-48 flex-1"
          value={judge[field]}
          placeholder={`${DEFAULT_JUDGE_MODEL} (default)`}
          disabled={readOnly}
          onChange={(event) => onJudgeChange({ [field]: event.target.value })}
        />
        {!readOnly &&
          MODEL_ALIASES.map((alias) => (
            <Button
              key={alias}
              variant="outline"
              size="xs"
              aria-label={`Use ${alias} for the ${session === 'checker' ? 'checkers' : 'parent judge'}`}
              onClick={() => onJudgeChange({ [field]: alias })}
            >
              {alias}
            </Button>
          ))}
      </div>
    )
  }

  const renderEffortField = (session: JudgeSession, label: string) => {
    const field = session === 'checker' ? 'checkerEffort' : 'parentEffort'
    const id = `setting-judge-${session}-effort`
    return renderField(
      id,
      `${label} effort`,
      'How hard the model thinks: low, medium, high, xhigh or max.',
      <Select
        value={judge[field] || DEFAULT_OPTION}
        disabled={readOnly}
        onValueChange={(value) => onJudgeChange({ [field]: value === DEFAULT_OPTION ? '' : value })}
      >
        <SelectTrigger id={id} className="w-full">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={DEFAULT_OPTION}>{`${DEFAULT_JUDGE_EFFORT} (default)`}</SelectItem>
          {JUDGE_EFFORTS.map((effort) => (
            <SelectItem key={effort} value={effort}>
              {effort}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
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
