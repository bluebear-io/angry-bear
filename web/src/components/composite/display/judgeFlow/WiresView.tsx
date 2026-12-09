import { cn } from '@shared/utils/cn'
import type { Wire, WireState } from './wires'

export type WiresViewProps = {
  wires: Wire[]
}

const strokeClass = (state: WireState): string => {
  switch (state) {
    case 'idle':
      return 'stroke-border'
    case 'lit':
      return 'stroke-flow-done'
    case 'active':
      return 'stroke-flow-active motion-safe:animate-dash-flow'
    default: {
      const exhaustive: never = state
      return exhaustive
    }
  }
}

export const WiresView = ({ wires }: WiresViewProps) => (
  <svg
    aria-hidden="true"
    className="pointer-events-none absolute inset-0 size-full overflow-visible"
  >
    {wires.map((wire) => (
      <line
        key={wire.id}
        data-wire={wire.id}
        data-animated={wire.state === 'active'}
        x1={wire.x1}
        y1={wire.y1}
        x2={wire.x2}
        y2={wire.y2}
        strokeWidth={3}
        strokeLinecap="square"
        strokeDasharray={wire.state === 'active' ? '8 4' : undefined}
        className={cn(strokeClass(wire.state))}
      />
    ))}
  </svg>
)
