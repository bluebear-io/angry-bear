import { CircleIcon } from 'lucide-react'
import { Badge } from '@components/base/Badge'
import { cn } from '@shared/utils/cn'
import type { AgentBadge, AgentStatus } from './types'

const DOT_CLASS: Record<AgentStatus, string> = {
  live: 'fill-success text-success',
  idle: 'fill-muted-foreground text-muted-foreground',
  missing: 'fill-destructive text-destructive',
}

export type AgentBadgesViewProps = {
  badges: AgentBadge[]
}

export const AgentBadgesView = ({ badges }: AgentBadgesViewProps) => (
  <ul className="flex flex-wrap items-center gap-2" aria-label="Agent health">
    {badges.map((badge) => (
      <li key={badge.agent}>
        <Badge variant="outline" className="gap-1.5">
          <CircleIcon aria-hidden className={cn('size-2', DOT_CLASS[badge.status])} />
          {badge.label}
        </Badge>
      </li>
    ))}
  </ul>
)
