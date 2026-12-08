import { Badge } from '@components/base/Badge'
import { Heading } from '@components/base/Heading'
import { Text } from '@components/base/Text'
import { cn } from '@shared/utils/cn'
import { BubbleListView } from './BubbleListView'
import { statusBadgeVariant } from './utils'
import type { NodeState } from './types'

export type FlowNodeViewProps = {
  node: NodeState
}

export const FlowNodeView = ({ node }: FlowNodeViewProps) => (
  <section
    aria-label={node.label}
    className={cn(
      'bg-card flex w-full max-w-md flex-col gap-2 rounded-xl border-2 p-3',
      node.status === 'running' ? 'border-primary' : 'border-border'
    )}
  >
    <div className="flex items-center justify-between gap-2">
      <Heading as="h3" variant="h4">
        {node.label}
      </Heading>
      <Badge variant={statusBadgeVariant(node.status)}>{node.status}</Badge>
    </div>
    <Text variant="caption">{node.detail}</Text>
    <BubbleListView owner={node.label} bubbles={node.bubbles} />
  </section>
)
