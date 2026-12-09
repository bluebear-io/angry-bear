import type { ReactNode } from 'react'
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
import { StateMessageView } from '@components/composite/display/StateMessageView'
import { DESTINATION_CHOICES } from '../consts'
import { effectivePattern } from '../utils'
import type { CheckDraft } from '../types'

export type CheckFormViewProps = {
  draft: CheckDraft
  skillNames: string[]
  // Why this machine cannot hold checks, once the server said so.
  machineUnavailable: string | undefined
  picker: ReactNode
  canSubmit: boolean
  submitting: boolean
  errorMessage: string | undefined
  onChange: (patch: Partial<CheckDraft>) => void
  onSubmit: () => void
  onCancel: () => void
}

export const CheckFormView = ({
  draft,
  skillNames,
  machineUnavailable,
  picker,
  canSubmit,
  submitting,
  errorMessage,
  onChange,
  onSubmit,
  onCancel,
}: CheckFormViewProps) => {
  const pattern = effectivePattern(draft)
  const editing = draft.replace !== undefined

  return (
    <Card>
      <CardHeader>
        <CardTitle>
          {editing ? `Edit what ${draft.skill} checks` : 'Check files with a skill'}
        </CardTitle>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        <div className="flex flex-col gap-1">
          <Text variant="label">Pick a file, or a folder to check every file in it</Text>
          <div className="border-border max-h-72 overflow-auto rounded-md border p-1">{picker}</div>
          <Text variant="caption">
            {pattern === '' ? 'Nothing picked yet.' : `checks: ${pattern}`}
          </Text>
        </div>
        <div className="grid gap-4 md:grid-cols-2">
          <div className="flex flex-col gap-1">
            <Label htmlFor="check-skill">Skill</Label>
            <Select
              value={draft.skill}
              disabled={editing}
              onValueChange={(skill) => onChange({ skill })}
            >
              <SelectTrigger id="check-skill" className="w-full">
                <SelectValue placeholder="Choose a skill" />
              </SelectTrigger>
              <SelectContent>
                {skillNames.map((name) => (
                  <SelectItem key={name} value={name}>
                    {name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          <div className="flex flex-col gap-1">
            <Label htmlFor="check-destination">Saved in</Label>
            <Select
              value={draft.destination}
              onValueChange={(value) =>
                onChange({ destination: value === 'machine' ? 'machine' : 'repo' })
              }
            >
              <SelectTrigger id="check-destination" className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {DESTINATION_CHOICES.map((choice) => (
                  <SelectItem
                    key={choice.value}
                    value={choice.value}
                    disabled={choice.value === 'machine' && machineUnavailable !== undefined}
                  >
                    {choice.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            {machineUnavailable && (
              <Text variant="caption">This machine is unavailable: {machineUnavailable}.</Text>
            )}
          </div>
        </div>
        <div className="flex flex-col gap-1">
          <Label htmlFor="check-custom">Custom pattern</Label>
          <Input
            id="check-custom"
            value={draft.custom}
            placeholder="Advanced: e.g. cmd/**/*_test.go. Used instead of the picked files."
            onChange={(event) => onChange({ custom: event.target.value })}
          />
        </div>
        {errorMessage && <StateMessageView kind="error" message={errorMessage} />}
        <div className="flex gap-2">
          <Button disabled={!canSubmit || submitting} onClick={onSubmit}>
            Save check
          </Button>
          <Button variant="outline" onClick={onCancel}>
            Cancel
          </Button>
        </div>
      </CardContent>
    </Card>
  )
}
