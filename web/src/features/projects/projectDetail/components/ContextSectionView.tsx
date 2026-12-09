import { Check, Plus, Trash2 } from 'lucide-react'
import { Badge } from '@components/base/Badge'
import { Button } from '@components/base/Button'
import { Heading } from '@components/base/Heading'
import { Text } from '@components/base/Text'
import type { ContextFile, ProjectContext } from '@api/apiTypes'

export type ContextSectionViewProps = {
  context: ProjectContext
  canPick: boolean
  onPick: () => void
  onRemove: (path: string) => void
}

export const ContextSectionView = ({
  context,
  canPick,
  onPick,
  onRemove,
}: ContextSectionViewProps) => {
  const renderAlways = (file: ContextFile) => (
    <li key={file.path} aria-label={file.path} className="flex items-center gap-2">
      {file.present && <Check aria-hidden className="text-primary size-4" />}
      <Text as="code" variant="bodySmall" className="font-mono">
        {file.path}
      </Text>
      <Text as="span" variant="caption">
        always
      </Text>
      {!file.present && <Badge variant="outline">not found</Badge>}
    </li>
  )

  const renderPicked = (file: ContextFile) => (
    <li key={file.path} aria-label={file.path} className="flex items-center justify-between gap-4">
      <div className="flex min-w-0 items-center gap-2">
        <Text as="code" variant="bodySmall" className="truncate font-mono">
          {file.path}
        </Text>
        {!file.present && <Badge variant="destructive">missing</Badge>}
      </div>
      <Button
        variant="ghost"
        size="icon"
        aria-label={`Remove ${file.path} from the context`}
        onClick={() => onRemove(file.path)}
      >
        <Trash2 aria-hidden className="size-4" />
      </Button>
    </li>
  )

  return (
    <section className="flex flex-col gap-2">
      <div className="flex items-center justify-between gap-4">
        <div className="flex flex-col gap-1">
          <Heading variant="h3">Root judge context</Heading>
          <Text variant="caption">
            The root judge reads these files on every push. A missing file is skipped.
          </Text>
        </div>
        <Button variant="outline" disabled={!canPick} onClick={onPick}>
          <Plus aria-hidden className="size-4" />
          Pick files
        </Button>
      </div>
      <ul className="flex flex-wrap gap-x-6 gap-y-1">{context.always.map(renderAlways)}</ul>
      {context.picked.length > 0 && (
        <ul className="flex flex-col gap-1">{context.picked.map(renderPicked)}</ul>
      )}
    </section>
  )
}
