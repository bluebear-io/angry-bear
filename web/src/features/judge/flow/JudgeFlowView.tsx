import { Link } from '@tanstack/react-router'
import { Button } from '@components/base/Button'
import { Heading } from '@components/base/Heading'
import { Text } from '@components/base/Text'
import {
  FlowGraphView,
  LiveFeedView,
  ROOT_ONLY_NOTE,
  money,
  plural,
} from '@components/composite/display/judgeFlow'
import { QueryStateView } from '@components/composite/display/QueryStateView'
import { cn } from '@shared/utils/cn'
import { formatElapsed, runCost, runStatus } from './utils'
import type { QueryState } from '@shared/utils/queryState'
import type { JudgeFlowData } from './types'
import type { RunStatus } from './utils'

export type JudgeFlowViewProps = {
  run: QueryState<JudgeFlowData>
  // Undefined until the run loads.
  elapsedSeconds: number | undefined
  onOpenChecker: (index: number) => void
}

const STATUS_CLASS: Record<RunStatus['tone'], string> = {
  active: 'bg-flow-done/25 text-flow-active',
  refused: 'bg-severity-critical-deep text-severity-critical-soft',
  passed: 'bg-success/20 text-success',
  warned: 'bg-severity-medium-deep text-severity-medium-soft',
}

export const JudgeFlowView = ({ run, elapsedSeconds, onOpenChecker }: JudgeFlowViewProps) => {
  const renderStat = (label: string, value: string, divided: boolean) => (
    <div className={cn('flex flex-col items-end px-3', divided && 'border-r')}>
      <Text as="span" variant="caption">
        {label}
      </Text>
      <Text as="span" size="base" className="font-mono">
        {value}
      </Text>
    </div>
  )

  const renderStrip = ({ meta, flow, summary, projectName }: JudgeFlowData) => {
    const status = runStatus(flow, summary)
    const covered = flow.rootOnly
      ? [ROOT_ONLY_NOTE]
      : [
          `${plural(flow.fileCount, 'file')} changed`,
          flow.skillCount === 1 ? '1 skill covers them' : `${flow.skillCount} skills cover them`,
        ]
    const details = [projectName, `session ${meta.session.slice(0, 8)}`, ...covered]
    return (
      <header className="flex flex-wrap items-center justify-between gap-4">
        <div className="flex min-w-0 flex-col gap-1.5">
          <div className="flex flex-wrap items-center gap-2.5">
            <Heading as="h1" variant="h2" className="break-all">
              git push · {meta.branch}
            </Heading>
            <Text
              as="span"
              size="xs"
              weight="semibold"
              className={cn('rounded-full px-2.5 py-0.5', STATUS_CLASS[status.tone])}
            >
              {status.text}
            </Text>
          </div>
          <Text variant="bodySmall" color="muted">
            {details.join(' · ')}
          </Text>
          {meta.contextMissing && meta.contextMissing.length > 0 && (
            <Text variant="bodySmall" color="muted">
              Context files missing: {meta.contextMissing.join(', ')}
            </Text>
          )}
          {meta.skippedFiles && meta.skippedFiles.length > 0 && (
            <Text variant="bodySmall" color="muted">
              Not judged: generated or lock files: {meta.skippedFiles.join(', ')}
            </Text>
          )}
        </div>
        <div className="flex items-center gap-2.5">
          {renderStat(
            'Elapsed',
            elapsedSeconds === undefined ? '—' : formatElapsed(elapsedSeconds),
            true
          )}
          {renderStat('Cost', money(runCost(flow, summary)), false)}
          <Button asChild variant="outline">
            <Link to="/judge">
              <Text as="span" variant="label">
                All runs
              </Text>
            </Link>
          </Button>
        </div>
      </header>
    )
  }

  const renderRun = (data: JudgeFlowData) => (
    <div className="flex flex-col gap-5">
      {renderStrip(data)}
      <div className="flex flex-wrap items-start gap-5">
        <div className="min-w-0 flex-[3_1_640px]">
          <FlowGraphView
            state={data.flow}
            summary={data.summary}
            checkerModel={data.checkerSession}
            parentModel={data.parentSession}
            onOpenChecker={onOpenChecker}
          />
        </div>
        <div className="min-w-0 flex-[1_1_300px]">
          <LiveFeedView
            items={data.flow.feed}
            started={data.meta.started}
            live={data.summary.status === 'running'}
          />
        </div>
      </div>
    </div>
  )

  return (
    <QueryStateView
      state={run}
      loadingMessage="Loading the run..."
      emptyMessage="This run has no data."
      isEmpty={() => false}
    >
      {renderRun}
    </QueryStateView>
  )
}
