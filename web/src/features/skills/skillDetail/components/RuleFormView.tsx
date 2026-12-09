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
import { StateMessageView } from '@components/composite/display/StateMessageView'
import { DESTINATION_LABELS, TOOL_OPTIONS } from '../../consts'
import { withCurrent } from '../../utils'
import type { RuleDestination } from '@api/apiTypes'
import type { FilterOption } from '@components/composite/controls/inputs/FilterSelectView'
import type { RuleDraft } from '../../types'

export type RuleFormViewProps = {
  title: string
  submitLabel: string
  draft: RuleDraft
  agentOptions: string[]
  // Shown only when the rule's project can be chosen, that is, for a new rule.
  projectOptions: FilterOption[] | undefined
  canSubmit: boolean
  submitting: boolean
  errorMessage: string | undefined
  onChange: (patch: Partial<RuleDraft>) => void
  onSubmit: () => void
  onCancel: () => void
}

const DESTINATIONS = Object.keys(DESTINATION_LABELS) as RuleDestination[]

export const RuleFormView = ({
  title,
  submitLabel,
  draft,
  agentOptions,
  projectOptions,
  canSubmit,
  submitting,
  errorMessage,
  onChange,
  onSubmit,
  onCancel,
}: RuleFormViewProps) => {
  const renderSelect = (
    id: string,
    label: string,
    value: string,
    options: { value: string; label: string }[],
    onValueChange: (value: string) => void
  ) => (
    <div className="flex flex-col gap-1">
      <Label htmlFor={id}>{label}</Label>
      <Select value={value} onValueChange={onValueChange}>
        <SelectTrigger id={id} className="w-full">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {options.map((option) => (
            <SelectItem key={option.value} value={option.value}>
              {option.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  )

  const renderTextField = (
    id: string,
    label: string,
    value: string,
    placeholder: string,
    field: 'path' | 'command'
  ) => (
    <div className="flex flex-col gap-1">
      <Label htmlFor={id}>{label}</Label>
      <Input
        id={id}
        value={value}
        placeholder={placeholder}
        onChange={(event) => onChange({ [field]: event.target.value })}
      />
    </div>
  )

  const toOptions = (values: string[]) => values.map((value) => ({ value, label: value }))

  return (
    <Card>
      <CardHeader>
        <CardTitle>{title}</CardTitle>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        <div className="grid gap-4 md:grid-cols-2">
          {projectOptions &&
            renderSelect('rule-project', 'Project', draft.project, projectOptions, (project) =>
              onChange({ project })
            )}
          {renderSelect(
            'rule-tool',
            'Tool',
            draft.tool,
            toOptions(withCurrent(TOOL_OPTIONS, draft.tool)),
            (tool) => onChange({ tool })
          )}
          {renderTextField('rule-path', 'Path (glob)', draft.path, '** or src/**', 'path')}
          {renderTextField(
            'rule-command',
            'Command (optional)',
            draft.command,
            'any, or e.g. git',
            'command'
          )}
          {renderSelect(
            'rule-agent',
            'Agent',
            draft.agent,
            toOptions(withCurrent(agentOptions, draft.agent)),
            (agent) => onChange({ agent })
          )}
          {renderSelect(
            'rule-destination',
            'Save to',
            draft.destination,
            DESTINATIONS.map((value) => ({ value, label: DESTINATION_LABELS[value] })),
            (destination) => onChange({ destination: destination === 'repo' ? 'repo' : 'machine' })
          )}
        </div>
        {errorMessage && <StateMessageView kind="error" message={errorMessage} />}
        <div className="flex gap-2">
          <Button disabled={!canSubmit || submitting} onClick={onSubmit}>
            {submitLabel}
          </Button>
          <Button variant="outline" onClick={onCancel}>
            Cancel
          </Button>
        </div>
      </CardContent>
    </Card>
  )
}
