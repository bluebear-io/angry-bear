import { Badge } from '@components/base/Badge'
import { Heading } from '@components/base/Heading'
import { Text } from '@components/base/Text'
import { cn } from '@shared/utils/cn'
import { location, runOutcome, severityTone } from './utils'
import type { RunSummary } from '@api/apiTypes'
import type { RunOutcome, Verdict, Violation } from './types'

export type VerdictCardViewProps = {
  // Undefined until the run writes its verdict event.
  verdict: Verdict | undefined
  summary: RunSummary
}

const outcomeLook = (outcome: RunOutcome): { title: string; className: string } => {
  switch (outcome) {
    case 'running':
      return { title: 'Waiting for the verdict', className: 'border-border border-dashed' }
    case 'passed':
      return { title: 'Push passed', className: 'border-success' }
    case 'warned':
      return { title: 'Passed with warnings', className: 'border-warning' }
    case 'refused':
      return { title: 'Push refused', className: 'border-destructive' }
    case 'error':
      return { title: 'Judge error', className: 'border-warning' }
    default: {
      const exhaustive: never = outcome
      return exhaustive
    }
  }
}

export const VerdictCardView = ({ verdict, summary }: VerdictCardViewProps) => {
  const outcome = runOutcome(summary)
  const look = outcomeLook(outcome)
  const violations = verdict?.violations ?? []

  const renderViolation = (violation: Violation, index: number) => (
    <li key={`${violation.file}-${violation.line}-${index}`} className="flex flex-col gap-1 py-2">
      <div className="flex flex-wrap items-center gap-2">
        <Text as="span" variant="label" className="break-all">
          {location(violation.file, violation.line)}
        </Text>
        <Badge variant="outline">{violation.skill}</Badge>
        {violation.severity && (
          <Text
            as="span"
            variant="caption"
            weight="semibold"
            className={severityTone(violation.severity).text}
          >
            {violation.severity}
          </Text>
        )}
      </div>
      <Text variant="bodySmall" weight="medium">
        {violation.rule}
      </Text>
      <Text variant="bodySmall" color="muted">
        {violation.why}
      </Text>
    </li>
  )

  const renderPending = () => (
    <Text variant="bodySmall" color="muted">
      The verdict appears when the parent judge answers.
    </Text>
  )

  const renderVerdict = () => (
    <>
      <Heading as="h3" variant="h3">
        {look.title}
      </Heading>
      {summary.message && <Text variant="bodySmall">{summary.message}</Text>}
      {violations.length > 0 && (
        <ol className="divide-border flex flex-col divide-y">{violations.map(renderViolation)}</ol>
      )}
    </>
  )

  return (
    <section
      aria-label="Verdict"
      className={cn(
        'bg-card flex w-full max-w-3xl flex-col gap-2 rounded-xl border-2 p-4',
        look.className
      )}
    >
      {outcome === 'running' ? renderPending() : renderVerdict()}
    </section>
  )
}
