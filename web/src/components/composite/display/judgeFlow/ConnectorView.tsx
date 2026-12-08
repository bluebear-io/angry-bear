import { cn } from '@shared/utils/cn'
import { connectorStrokeClass } from './utils'
import type { FlowStatus } from './types'

export type ConnectorViewProps = {
  status: FlowStatus
}

// The dashes flow only while the session at the end of the line is working.
export const ConnectorView = ({ status }: ConnectorViewProps) => {
  const animated = status === 'running'

  return (
    <svg
      aria-hidden="true"
      data-animated={animated}
      className="h-8 w-2 shrink-0"
      viewBox="0 0 2 32"
      preserveAspectRatio="none"
    >
      <line
        x1="1"
        y1="0"
        x2="1"
        y2="32"
        strokeWidth="2"
        strokeDasharray="4 4"
        className={cn(connectorStrokeClass(status), animated && 'motion-safe:animate-dash-flow')}
      />
    </svg>
  )
}
