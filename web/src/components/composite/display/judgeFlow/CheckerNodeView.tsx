import { Badge } from '@components/base/Badge'
import { Text } from '@components/base/Text'
import { TruncationTooltipCell } from '@components/composite/dataTable/TruncationTooltipCell'
import { cn } from '@shared/utils/cn'
import { BubbleListView } from './BubbleListView'
import { statusBadgeVariant } from './utils'
import type { CheckerState } from './types'

export type CheckerNodeViewProps = {
  checker: CheckerState
}

export const CheckerNodeView = ({ checker }: CheckerNodeViewProps) => {
  const renderHeader = () => (
    <div className="flex min-w-0 items-center justify-between gap-2">
      <TruncationTooltipCell content={checker.name} className="font-medium" />
      <Badge variant={statusBadgeVariant(checker.status)} className="shrink-0">
        {checker.status}
      </Badge>
    </div>
  )

  const renderStats = () => (
    <Text variant="caption">
      {checker.skill} · {checker.files} {checker.files === 1 ? 'file' : 'files'}
      {checker.cost !== undefined && ` · $${checker.cost.toFixed(2)}`}
      {checker.seconds !== undefined && ` · ${checker.seconds} s`}
    </Text>
  )

  return (
    <section
      aria-label={checker.name}
      className={cn(
        'bg-card flex w-full min-w-0 flex-col gap-2 rounded-xl border p-3',
        checker.status === 'running' && 'border-primary',
        checker.status === 'failed' && 'border-destructive'
      )}
    >
      {renderHeader()}
      {renderStats()}
      {checker.failure && (
        <Text variant="bodySmall" color="destructive" className="break-words">
          {checker.failure}
        </Text>
      )}
      <BubbleListView owner={checker.name} bubbles={checker.bubbles} />
    </section>
  )
}
