import { Button } from '@components/base/Button'
import { Text } from '@components/base/Text'
import { cn } from '@shared/utils/cn'
import { DROPPED_LABEL } from './consts'
import { SpeechBubbleView } from './SpeechBubbleView'
import {
  checkerTone,
  fileTone,
  keptFindings,
  location,
  money,
  nodeBorderClass,
  plural,
  severityTone,
  tagToneClass,
  toneDotClass,
  toneTextClass,
} from './utils'
import type { CheckerState, Finding, Tone } from './types'

export type CheckerNodeViewProps = {
  checker: CheckerState
  // The checkers' model and effort, when the run recorded them.
  model: string | undefined
  // Opens the checker's review; the card is not clickable without it.
  onOpen?: () => void
}

const tagText = (checker: CheckerState, tone: Tone): string => {
  switch (checker.status) {
    case 'waiting':
      return 'waiting'
    case 'running':
      return 'checking'
    case 'failed':
      return 'failed'
    case 'done': {
      const count = keptFindings(checker).filter(
        (finding) => severityTone(finding.severity) === tone
      ).length
      switch (tone) {
        case 'block':
          return plural(count, 'block')
        case 'ask':
          return plural(count, 'ask')
        case 'warn':
          return plural(count, 'warn')
        default:
          return 'pass'
      }
    }
    default: {
      const exhaustive: never = checker.status
      return exhaustive
    }
  }
}

const tagClass = (checker: CheckerState, tone: Tone): string => {
  switch (checker.status) {
    case 'waiting':
      return 'text-muted-foreground'
    case 'running':
      return 'text-flow-active'
    case 'failed':
    case 'done':
      return toneTextClass(tone === 'neutral' ? 'pass' : tone)
    default: {
      const exhaustive: never = checker.status
      return exhaustive
    }
  }
}

export const CheckerNodeView = ({ checker, model, onOpen }: CheckerNodeViewProps) => {
  const tone = checkerTone(checker)

  const renderHeader = () => (
    <div className="flex items-start justify-between gap-2">
      <div className="flex min-w-0 flex-col">
        <Text variant="label" weight="semibold" className="break-words">
          {checker.skill}
        </Text>
        {checker.name !== checker.skill && (
          <Text variant="caption" className="break-words">
            {checker.name}
          </Text>
        )}
      </div>
      <Text
        as="span"
        size="xs"
        weight="semibold"
        className={cn('bg-page-canvas shrink-0 rounded-full px-2 py-0.5', tagClass(checker, tone))}
      >
        {tagText(checker, tone)}
      </Text>
    </div>
  )

  const renderFile = (file: string) => {
    const hit = fileTone(checker, file)
    return (
      <li key={file} className="flex min-w-0 items-center gap-1.5">
        <div
          aria-hidden
          className={cn(
            'size-1.5 shrink-0 rounded-full',
            hit === 'neutral' ? 'bg-muted-foreground' : toneDotClass(hit)
          )}
        />
        <Text
          as="span"
          size="xs"
          title={file}
          className={cn('truncate font-mono', toneTextClass(hit))}
        >
          {file}
        </Text>
      </li>
    )
  }

  const spent = [
    checker.cost !== undefined && money(checker.cost),
    checker.seconds !== undefined && `${checker.seconds} s`,
  ]
    .filter(Boolean)
    .join(' · ')

  const renderStats = () => (
    <div className="flex flex-col">
      <Text variant="caption">
        {model ? `${model} checker` : 'checker'} · {plural(checker.files.length, 'file')}
      </Text>
      {spent && <Text variant="caption">{spent}</Text>}
    </div>
  )

  const renderFinding = (finding: Finding, index: number) => {
    const findingTone = finding.dropped ? 'neutral' : severityTone(finding.severity)
    return (
      <li
        key={`${finding.file}-${finding.line}-${index}`}
        data-dropped={finding.dropped || undefined}
        className={cn('flex items-baseline gap-2', finding.dropped && 'opacity-60')}
      >
        <Text
          as="span"
          size="xs"
          weight="bold"
          className={cn('shrink-0 rounded px-1.5 uppercase', tagToneClass(findingTone))}
        >
          {finding.severity ?? 'note'}
        </Text>
        <Text as="span" size="xs" className="min-w-0 break-words">
          <Text as="span" size="xs" className="font-mono">
            {location(finding.file, finding.line)}
          </Text>{' '}
          <Text as="span" size="xs" color="muted">
            {finding.summary}
          </Text>
          {finding.dropped && (
            <Text as="span" size="xs" color="muted" className="italic">
              {' '}
              · {DROPPED_LABEL}
            </Text>
          )}
        </Text>
      </li>
    )
  }

  return (
    <div data-flow-node="checker" className="relative flex w-56 flex-col gap-2">
      <section
        aria-label={checker.name}
        data-status={checker.status}
        className={cn(
          'bg-card relative flex min-h-33 flex-col gap-2 rounded-xl border-2 p-3',
          nodeBorderClass(checker.status, tone),
          checker.status === 'running' && 'motion-safe:animate-flow-pulse',
          onOpen && 'has-[>button:hover]:bg-hover'
        )}
      >
        {onOpen && (
          <Button
            variant="ghost"
            aria-label={`Review ${checker.name}`}
            onClick={onOpen}
            className="absolute inset-0 h-auto rounded-xl bg-transparent p-0 hover:bg-transparent dark:hover:bg-transparent"
          />
        )}
        {renderHeader()}
        {renderStats()}
        <ul aria-label={`${checker.name} files`} className="flex flex-col gap-1">
          {checker.files.map(renderFile)}
        </ul>
        {checker.failure && (
          <Text variant="caption" color="destructive" className="break-words">
            {checker.failure}
          </Text>
        )}
      </section>
      {checker.bubble && (
        <SpeechBubbleView key={checker.bubble.seq} owner={checker.name} bubble={checker.bubble} />
      )}
      {checker.findings.length > 0 && (
        <ol aria-label={`${checker.name} findings`} className="flex flex-col gap-1.5 px-1">
          {checker.findings.map(renderFinding)}
        </ol>
      )}
    </div>
  )
}
