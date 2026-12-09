import { Text } from '@components/base/Text'
import { CheckerNodeView } from './CheckerNodeView'
import { FlowNodeView } from './FlowNodeView'
import { useFlowLayout } from './useFlowLayout'
import { money } from './utils'
import { VerdictCardView } from './VerdictCardView'
import { flowWires } from './wires'
import { WiresView } from './WiresView'
import type { RunSummary } from '@api/apiTypes'
import type { FlowState, Tone } from './types'

export type FlowGraphViewProps = {
  state: FlowState
  // The server's summary decides whether the verdict refuses the push.
  summary: RunSummary
  // Each session's model and effort, when the run recorded them.
  checkerModel: string | undefined
  parentModel: string | undefined
  // Opens a checker's review by its index.
  onOpenChecker?: (index: number) => void
}

const verdictTone = (summary: RunSummary): Tone => {
  if (summary.status === 'running') return 'neutral'
  if (summary.status === 'error') return 'failed'
  if (summary.refused) return 'block'
  return summary.warnings > 0 ? 'warn' : 'pass'
}

export const FlowGraphView = ({
  state,
  summary,
  checkerModel,
  parentModel,
  onOpenChecker,
}: FlowGraphViewProps) => {
  const { ref, layout } = useFlowLayout(state.checkers.length)
  const wires = layout
    ? flowWires(
        layout,
        state.checkers.map((checker) => checker.status),
        state.parent.status
      )
    : []

  const rootBubble =
    state.root.status === 'done'
      ? { text: state.root.says, tone: 'neutral' as const, seq: -1 }
      : undefined

  const parentStats = [
    state.parent.cost !== undefined && money(state.parent.cost),
    state.parent.seconds !== undefined && `${state.parent.seconds} s`,
  ]
    .filter(Boolean)
    .join(' · ')

  return (
    <section
      aria-label="Judge flow"
      className="bg-card flex min-w-0 flex-col items-center gap-4.5 rounded-xl border px-4 pt-6 pb-7"
    >
      <div ref={ref} className="relative flex w-full flex-col items-center gap-10 px-3">
        <WiresView wires={wires} />
        <FlowNodeView
          kind="root"
          title="Root judge"
          detail="reads the push, splits it by skill"
          status={state.root.status}
          tone="pass"
          bubble={rootBubble}
        />
        {state.checkers.length === 0 ? (
          <Text variant="bodySmall" color="muted">
            This run has no checkers.
          </Text>
        ) : (
          <ol
            aria-label="Checkers"
            className="relative flex w-full flex-wrap items-start justify-center gap-x-4 gap-y-14"
          >
            {state.checkers.map((checker) => (
              <li key={checker.index}>
                <CheckerNodeView
                  checker={checker}
                  model={checkerModel}
                  onOpen={onOpenChecker && (() => onOpenChecker(checker.index))}
                />
              </li>
            ))}
          </ol>
        )}
        <FlowNodeView
          kind="parent"
          title="Parent judge · verdict"
          detail={`${parentModel ? `${parentModel} · ` : ''}weighs findings, drops duplicates`}
          status={state.parent.status}
          tone={verdictTone(summary)}
          bubble={state.parent.bubble}
          stats={parentStats || undefined}
        />
      </div>
      <VerdictCardView verdict={state.verdict} summary={summary} />
    </section>
  )
}
