import { Badge } from '@components/base/Badge'
import { Text } from '@components/base/Text'
import { cn } from '@shared/utils/cn'
import { location, plural, runOutcome, tagToneClass } from './utils'
import type { RunSummary } from '@api/apiTypes'
import type { RunOutcome, Tone, Verdict, Violation } from './types'

export type VerdictCardViewProps = {
  // Undefined until the run writes its verdict event.
  verdict: Verdict | undefined
  summary: RunSummary
}

type Look = { title: string; note: string; className: string; titleClass: string }

const outcomeLook = (outcome: RunOutcome, summary: RunSummary): Look => {
  switch (outcome) {
    case 'running':
      return {
        title: 'Waiting for the verdict',
        note: 'The verdict appears when the parent judge answers.',
        className: 'border-border border-dashed',
        titleClass: 'text-muted-foreground',
      }
    case 'passed':
      return {
        title: 'Push passed',
        note: 'no violations: the push went through',
        className: 'border-success bg-success/10',
        titleClass: 'text-success',
      }
    case 'warned':
      return {
        title: `Passed with ${plural(summary.warnings, 'warning')}`,
        note: 'the push went through; the agent gets the warnings after it',
        className: 'border-severity-medium bg-severity-medium-deep/20',
        titleClass: 'text-severity-medium-soft',
      }
    case 'refused':
      return {
        title: `Push refused · ${plural(summary.blocking, 'block')}, ${plural(summary.warnings, 'warning')}`,
        note: "sent to the agent as the hook's answer",
        className:
          'border-severity-critical bg-severity-critical-deep/20 motion-safe:animate-verdict-shake',
        titleClass: 'text-severity-critical-soft',
      }
    case 'error':
      return {
        title: 'Judge error',
        note: 'the judge could not decide; see why below',
        className: 'border-warning',
        titleClass: 'text-warning',
      }
    case 'overridden':
      return {
        title: summary.overridden
          ? `Push overridden · ${plural(summary.overridden, 'violation')} let through`
          : 'Push overridden',
        note: 'pushed with -o angry-bear-override: the judge did not run',
        className: 'border-severity-high bg-severity-high-deep/20',
        titleClass: 'text-severity-high-soft',
      }
    default: {
      const exhaustive: never = outcome
      return exhaustive
    }
  }
}

// The server decides which violations refuse; a refusing "ask" waits for the user.
const violationTone = (violation: Violation, refuses: boolean): Tone => {
  if (!refuses) return 'warn'
  return violation.severity === 'ask' ? 'ask' : 'block'
}

export const VerdictCardView = ({ verdict, summary }: VerdictCardViewProps) => {
  const outcome = runOutcome(summary)
  const look = outcomeLook(outcome, summary)
  const violations = verdict?.violations ?? []
  const refusing = new Set(summary.refusing ?? [])

  const renderViolation = (violation: Violation, index: number) => {
    const tone = violationTone(violation, refusing.has(index))
    return (
      <li
        key={`${violation.file}-${violation.line}-${index}`}
        className="flex items-baseline gap-2.5"
      >
        <Text
          as="span"
          size="xs"
          weight="bold"
          className={cn('shrink-0 rounded px-1.5 py-0.5 uppercase', tagToneClass(tone))}
        >
          {tone}
        </Text>
        <div className="flex min-w-0 flex-col gap-0.5">
          <div className="flex flex-wrap items-center gap-2">
            <Text as="span" size="sm" className="font-mono break-all">
              {location(violation.file, violation.line)}
            </Text>
            <Badge variant="outline">{violation.skill}</Badge>
          </div>
          <Text variant="bodySmall" weight="medium">
            {violation.rule}
          </Text>
          <Text variant="bodySmall" color="muted">
            {violation.why}
          </Text>
          {violation.question && <Text variant="bodySmall">{violation.question}</Text>}
        </div>
      </li>
    )
  }

  return (
    <section
      aria-label="Verdict"
      data-outcome={outcome}
      className={cn(
        'bg-card flex w-full max-w-190 flex-col gap-2.5 rounded-xl border-2 px-4.5 py-4',
        look.className
      )}
    >
      <div className="flex flex-wrap items-center justify-between gap-2.5">
        <Text size="base" weight="bold" className={look.titleClass}>
          {look.title}
        </Text>
        <Text variant="caption">{look.note}</Text>
      </div>
      {summary.message && <Text variant="bodySmall">{summary.message}</Text>}
      {violations.length > 0 && (
        <ol className="flex flex-col gap-3">{violations.map(renderViolation)}</ol>
      )}
    </section>
  )
}
