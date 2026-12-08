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
import type { SettingsLevel } from '@api/apiTypes'
import type { QueryState } from '@shared/utils/queryState'
import type { SettingsDraft } from './types'

export type SettingsViewProps = {
  // Ready carries no data: the form edits `draft`.
  settings: QueryState<null>
  draft: SettingsDraft
  level: SettingsLevel
  projectRoot: string
  checkoutPaths: string[]
  agentOptions: string[]
  canSave: boolean
  saving: boolean
  saved: boolean
  saveError: string | undefined
  checkoutError: string | undefined
  onLevelChange: (level: SettingsLevel) => void
  onDraftChange: (patch: Partial<SettingsDraft>) => void
  onCheckoutChange: (root: string) => void
  onSave: () => void
}

export const SettingsView = ({
  settings,
  draft,
  level,
  projectRoot,
  checkoutPaths,
  agentOptions,
  canSave,
  saving,
  saved,
  saveError,
  checkoutError,
  onLevelChange,
  onDraftChange,
  onCheckoutChange,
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
        aria-invalid={!/^\d+$/.test(value.trim())}
        onChange={(event) => onDraftChange({ [field]: event.target.value })}
      />
    )

  const renderLevelToggle = () => (
    <div className="flex items-center gap-2">
      <Text variant="bodySmall" color="muted">
        Saving to
      </Text>
      {(['project', 'global'] as const).map((option) => (
        <Button
          key={option}
          size="sm"
          variant={option === level ? 'default' : 'outline'}
          aria-pressed={option === level}
          onClick={() => onLevelChange(option)}
        >
          {option}
        </Button>
      ))}
    </div>
  )

  const renderProjectRoot = () =>
    checkoutPaths.length > 1
      ? renderField(
          'setting-project-root',
          'Project root',
          SETTING_DESCRIPTIONS.projectRoot,
          <Select value={projectRoot} onValueChange={onCheckoutChange}>
            <SelectTrigger id="setting-project-root" className="w-full">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {checkoutPaths.map((path) => (
                <SelectItem key={path} value={path}>
                  {path}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        )
      : renderField(
          'setting-project-root',
          'Project root',
          SETTING_DESCRIPTIONS.projectRootReadonly,
          <Input id="setting-project-root" value={projectRoot} readOnly />
        )

  const renderForm = () => (
    <Card>
      <CardHeader>
        <CardTitle>Configuration</CardTitle>
      </CardHeader>
      <CardContent className="flex max-w-xl flex-col gap-5">
        {renderLevelToggle()}
        {level === 'project' && renderProjectRoot()}
        {checkoutError && <StateMessageView kind="error" message={checkoutError} />}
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
        <div className="flex items-center gap-3">
          <Button disabled={!canSave || saving} onClick={onSave}>
            Save settings
          </Button>
          {saved && (
            <Text variant="bodySmall" color="muted" role="status">
              Saved to {level} config.
            </Text>
          )}
        </div>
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
