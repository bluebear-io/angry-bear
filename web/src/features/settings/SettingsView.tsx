import { Button } from '@components/base/Button'
import { Card, CardContent, CardHeader, CardTitle } from '@components/base/Card'
import { Input } from '@components/base/Input'
import { Label } from '@components/base/Label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@components/base/Select'
import { Text } from '@components/base/Text'
import { PageHeaderView } from '@components/composite/display/PageHeaderView'
import { QueryStateView } from '@components/composite/display/QueryStateView'
import { StateMessageView } from '@components/composite/display/StateMessageView'
import { SETTING_DESCRIPTIONS } from './consts'
import type { ReactNode } from 'react'
import type { QueryState } from '@shared/utils/queryState'
import type { SettingsDraft } from './types'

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
  onDraftChange: (patch: Partial<SettingsDraft>) => void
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
  onSave,
}: SettingsViewProps) => {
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

  const renderForm = () => (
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
        {saveError && <StateMessageView kind="error" message={saveError} />}
        {!readOnly && renderActions()}
      </CardContent>
    </Card>
  )

  return (
    <div className="flex flex-col gap-4">
      <PageHeaderView title="Settings" description="Enforcement settings for angry-bear." />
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
