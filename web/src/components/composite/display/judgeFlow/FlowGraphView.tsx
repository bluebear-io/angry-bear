import { Text } from '@components/base/Text'
import { CheckerNodeView } from './CheckerNodeView'
import { ConnectorView } from './ConnectorView'
import { FlowNodeView } from './FlowNodeView'
import { VerdictCardView } from './VerdictCardView'
import type { RunSummary } from '@api/apiTypes'
import type { CheckerState, FlowState } from './types'

export type FlowGraphViewProps = {
  state: FlowState
  // The server's summary decides whether the verdict refuses the push.
  summary: RunSummary
}

export const FlowGraphView = ({ state, summary }: FlowGraphViewProps) => {
  const renderChecker = (checker: CheckerState) => (
    <li key={checker.index} className="flex min-w-0 flex-col items-center">
      <ConnectorView status={checker.status} />
      <CheckerNodeView checker={checker} />
      <ConnectorView status={checker.status} />
    </li>
  )

  const renderCheckers = () =>
    state.checkers.length === 0 ? (
      <Text variant="bodySmall" color="muted" className="py-4">
        This run has no checkers.
      </Text>
    ) : (
      <ol aria-label="Checkers" className="grid w-full gap-x-4 sm:grid-cols-2 xl:grid-cols-3">
        {state.checkers.map(renderChecker)}
      </ol>
    )

  return (
    <div className="flex flex-col items-center">
      <FlowNodeView node={state.root} />
      {renderCheckers()}
      <FlowNodeView node={state.parent} />
      <ConnectorView status={state.parent.status} />
      <VerdictCardView verdict={state.verdict} summary={summary} />
    </div>
  )
}
