import { Link } from '@tanstack/react-router'
import { Button } from '@components/base/Button'
import { Text } from '@components/base/Text'
import { FlowGraphView } from '@components/composite/display/judgeFlow'
import { PageHeaderView } from '@components/composite/display/PageHeaderView'
import { QueryStateView } from '@components/composite/display/QueryStateView'
import type { QueryState } from '@shared/utils/queryState'
import type { JudgeFlowData } from './types'

export type JudgeFlowViewProps = {
  run: QueryState<JudgeFlowData>
}

export const JudgeFlowView = ({ run }: JudgeFlowViewProps) => {
  const renderBackLink = () => (
    <Button asChild variant="ghost">
      <Link to="/judge">
        <Text as="span" variant="label">
          All runs
        </Text>
      </Link>
    </Button>
  )

  const renderRun = ({ meta, flow, summary }: JudgeFlowData) => (
    <div className="flex flex-col gap-4">
      <Text variant="caption" className="break-all">
        {meta.top} · {meta.branch} · started {new Date(meta.started).toLocaleString()} · total cost
        ${summary.totalCost.toFixed(2)}
      </Text>
      <FlowGraphView state={flow} summary={summary} />
    </div>
  )

  return (
    <div className="flex flex-col gap-4">
      <PageHeaderView
        title="Judge run"
        description="The root judge splits the push across skill checkers; the parent judge weighs what they found."
        actions={renderBackLink()}
      />
      <QueryStateView
        state={run}
        loadingMessage="Loading the run..."
        emptyMessage="This run has no data."
        isEmpty={() => false}
      >
        {renderRun}
      </QueryStateView>
    </div>
  )
}
