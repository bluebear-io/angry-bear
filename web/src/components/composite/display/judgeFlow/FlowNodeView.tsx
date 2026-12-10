import { ListChecks, Scale } from 'lucide-react'
import { Text } from '@components/base/Text'
import { cn } from '@shared/utils/cn'
import { SpeechBubbleView } from './SpeechBubbleView'
import { nodeBorderClass } from './utils'
import type { Bubble, FlowStatus, Tone } from './types'

export type FlowNodeKind = 'root' | 'parent'

export type FlowNodeViewProps = {
  kind: FlowNodeKind
  title: string
  detail: string
  status: FlowStatus
  tone: Tone
  bubble: Bubble | undefined
  // Shown under the detail once the session is done, such as its cost.
  stats?: string
}

const iconOf = (kind: FlowNodeKind) => {
  switch (kind) {
    case 'root':
      return (
        <div className="bg-severity-medium-deep/40 flex size-9.5 shrink-0 items-center justify-center rounded-lg">
          <Scale aria-hidden className="text-severity-medium size-5.5" />
        </div>
      )
    case 'parent':
      return (
        <div className="bg-flow-done/20 flex size-9.5 shrink-0 items-center justify-center rounded-lg">
          <ListChecks aria-hidden className="text-flow-active size-5.5" />
        </div>
      )
    default: {
      const exhaustive: never = kind
      return exhaustive
    }
  }
}

export const FlowNodeView = ({
  kind,
  title,
  detail,
  status,
  tone,
  bubble,
  stats,
}: FlowNodeViewProps) => (
  <div data-flow-node={kind} className="relative flex w-75 max-w-full flex-col items-center gap-2">
    <section
      aria-label={title}
      data-status={status}
      className={cn(
        'bg-card flex w-full items-center gap-3 rounded-xl border-2 px-3.5 py-3',
        nodeBorderClass(status, tone),
        status === 'running' && 'motion-safe:animate-flow-pulse'
      )}
    >
      {iconOf(kind)}
      <div className="flex min-w-0 flex-col">
        <Text variant="label" weight="semibold">
          {title}
        </Text>
        <Text variant="caption">{detail}</Text>
        {stats && <Text variant="caption">{stats}</Text>}
      </div>
    </section>
    {bubble && <SpeechBubbleView key={bubble.seq} owner={title} bubble={bubble} />}
  </div>
)
