import type { ReactNode } from 'react'
import { Button } from '@components/base/Button'
import { Card, CardContent, CardHeader, CardTitle } from '@components/base/Card'
import { Text } from '@components/base/Text'
import { StateMessageView } from '@components/composite/display/StateMessageView'

export type ContextFormViewProps = {
  picked: string[]
  picker: ReactNode
  submitting: boolean
  errorMessage: string | undefined
  onSubmit: () => void
  onCancel: () => void
}

export const ContextFormView = ({
  picked,
  picker,
  submitting,
  errorMessage,
  onSubmit,
  onCancel,
}: ContextFormViewProps) => (
  <Card>
    <CardHeader>
      <CardTitle>Pick files for the root judge</CardTitle>
    </CardHeader>
    <CardContent className="flex flex-col gap-4">
      <div className="flex flex-col gap-1">
        <div className="border-border max-h-72 overflow-auto rounded-md border p-1">{picker}</div>
        <Text variant="caption">
          {picked.length === 1 ? '1 file picked.' : `${picked.length} files picked.`} AGENTS.md and
          CLAUDE.md are always read.
        </Text>
      </div>
      {errorMessage && <StateMessageView kind="error" message={errorMessage} />}
      <div className="flex gap-2">
        <Button disabled={submitting} onClick={onSubmit}>
          Save context files
        </Button>
        <Button variant="outline" onClick={onCancel}>
          Cancel
        </Button>
      </div>
    </CardContent>
  </Card>
)
