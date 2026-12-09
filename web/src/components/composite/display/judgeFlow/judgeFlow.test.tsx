import { render, screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { FlowGraphView, buildFlowState } from '.'
import {
  ERRORS_CHECKER,
  ERROR_MESSAGE,
  ERROR_SUMMARY,
  ERROR_VERDICT_EVENTS,
  MID_RUN_EVENT_COUNT,
  REFUSED_SUMMARY,
  REFUSED_VERDICT,
  RUNNING_SUMMARY,
  SAMPLE_RUN_EVENTS,
  SAMPLE_RUN_META,
  TESTS_CHECKER,
  UNREADABLE_REASON,
  VIEWS_CHECKER,
  WARNING_ONLY_EVENTS,
  WARNING_ONLY_SUMMARY,
  WRITE_ERROR_SUMMARY,
} from './sampleRun'
import type { RunEvent, RunSummary } from '@api/apiTypes'

const flow = (events: RunEvent[], summary: RunSummary = RUNNING_SUMMARY) => (
  <FlowGraphView state={buildFlowState(SAMPLE_RUN_META, events)} summary={summary} />
)

const renderFlow = (events: RunEvent[], summary?: RunSummary) => render(flow(events, summary))

const checker = (name: string) => screen.getByRole('region', { name })

const animatedConnectors = (container: HTMLElement) =>
  container.querySelectorAll('[data-animated="true"]').length

describe('judge flow', () => {
  it('shows each checker as waiting, running or done from the events so far', () => {
    renderFlow(SAMPLE_RUN_EVENTS.slice(0, MID_RUN_EVENT_COUNT))

    expect(within(checker(ERRORS_CHECKER)).getByText('done')).toBeInTheDocument()
    expect(within(checker(TESTS_CHECKER)).getByText('running')).toBeInTheDocument()
    expect(within(checker(VIEWS_CHECKER)).getByText('waiting')).toBeInTheDocument()
  })

  it('mounts a finding bubble, with its severity, only once its event arrives', () => {
    const findingIndex = SAMPLE_RUN_EVENTS.findIndex((event) => event.type === 'finding')
    const { rerender } = renderFlow(SAMPLE_RUN_EVENTS.slice(0, findingIndex))

    expect(screen.queryByText(new RegExp(WRITE_ERROR_SUMMARY))).not.toBeInTheDocument()

    rerender(flow(SAMPLE_RUN_EVENTS.slice(0, findingIndex + 1)))

    const bubble = within(checker(ERRORS_CHECKER))
      .getByText(new RegExp(WRITE_ERROR_SUMMARY))
      .closest('li')
    expect(bubble).not.toBeNull()
    expect(within(bubble as HTMLElement).getByText('block')).toBeInTheDocument()
    expect(bubble).toHaveTextContent('internal/judge/job.go:88')
  })

  it('animates connector lines only while a checker or the parent runs', () => {
    const { container, rerender } = renderFlow(SAMPLE_RUN_EVENTS.slice(0, MID_RUN_EVENT_COUNT))

    // Only the tests checker runs: its line in and its line out.
    expect(animatedConnectors(container)).toBe(2)

    rerender(flow(SAMPLE_RUN_EVENTS, REFUSED_SUMMARY))

    expect(animatedConnectors(container)).toBe(0)
  })

  it('lists every violation of a refused verdict', () => {
    renderFlow(SAMPLE_RUN_EVENTS, REFUSED_SUMMARY)

    const verdict = screen.getByRole('region', { name: 'Verdict' })
    expect(within(verdict).getByText('Push refused')).toBeInTheDocument()
    for (const violation of REFUSED_VERDICT.violations ?? []) {
      const item = within(verdict).getByText(`${violation.file}:${violation.line}`).closest('li')
      expect(item).not.toBeNull()
      const row = within(item as HTMLElement)
      expect(row.getByText(violation.skill)).toBeInTheDocument()
      expect(row.getByText(violation.rule)).toBeInTheDocument()
      expect(row.getByText(violation.why)).toBeInTheDocument()
    }
  })

  it('calls a fail with only warnings a pass with warnings, not a refusal', () => {
    renderFlow(WARNING_ONLY_EVENTS, WARNING_ONLY_SUMMARY)

    const verdict = screen.getByRole('region', { name: 'Verdict' })
    expect(within(verdict).getByText('Passed with warnings')).toBeInTheDocument()
    expect(within(verdict).queryByText('Push refused')).not.toBeInTheDocument()
  })

  it('shows the reason of an error verdict', () => {
    renderFlow(ERROR_VERDICT_EVENTS, ERROR_SUMMARY)

    const verdict = screen.getByRole('region', { name: 'Verdict' })
    expect(within(verdict).getByText('Judge error')).toBeInTheDocument()
    expect(within(verdict).getByText(ERROR_MESSAGE)).toBeInTheDocument()
  })

  it('marks a checker that gave no readable verdict as failed, with the reason', () => {
    renderFlow(ERROR_VERDICT_EVENTS, ERROR_SUMMARY)

    const tests = within(checker(TESTS_CHECKER))
    expect(tests.getByText('failed')).toBeInTheDocument()
    expect(tests.getByText(UNREADABLE_REASON)).toBeInTheDocument()
    expect(within(checker(ERRORS_CHECKER)).getByText('done')).toBeInTheDocument()
  })

  it('shows the parent judge working on its own events', () => {
    const parentToolIndex = SAMPLE_RUN_EVENTS.findIndex((event) => event.checker === 'parent')
    renderFlow(SAMPLE_RUN_EVENTS.slice(0, parentToolIndex + 1))

    const parent = screen.getByRole('region', { name: 'Parent judge' })
    expect(within(parent).getByText('running')).toBeInTheDocument()
    expect(within(parent).getByText('Read internal/judge/job.go')).toBeInTheDocument()
  })

  it('tells apart two checkers that share an aspect name', () => {
    const [errors] = SAMPLE_RUN_META.checkers ?? []
    const meta = { ...SAMPLE_RUN_META, checkers: [errors, errors] }
    const events: RunEvent[] = [
      {
        type: 'checker_started',
        at: SAMPLE_RUN_META.started,
        checker: ERRORS_CHECKER,
        checkerIndex: 1,
      },
      {
        type: 'tool_use',
        at: SAMPLE_RUN_META.started,
        checker: ERRORS_CHECKER,
        checkerIndex: 1,
        tool: 'Read',
        path: 'b.go',
      },
    ]
    render(<FlowGraphView state={buildFlowState(meta, events)} summary={RUNNING_SUMMARY} />)

    const [first, second] = screen.getAllByRole('region', { name: ERRORS_CHECKER })
    expect(within(first).getByText('waiting')).toBeInTheDocument()
    expect(within(first).queryByText('Read b.go')).not.toBeInTheDocument()
    expect(within(second).getByText('running')).toBeInTheDocument()
    expect(within(second).getByText('Read b.go')).toBeInTheDocument()
  })

  it('replays a finished run into the same final view as following it live', () => {
    const live = renderFlow([])
    SAMPLE_RUN_EVENTS.forEach((_, index) =>
      live.rerender(flow(SAMPLE_RUN_EVENTS.slice(0, index + 1)))
    )
    // The stream sends the run's new summary right after its verdict event.
    live.rerender(flow(SAMPLE_RUN_EVENTS, REFUSED_SUMMARY))
    const liveMarkup = live.container.innerHTML
    live.unmount()

    const replay = renderFlow(SAMPLE_RUN_EVENTS, REFUSED_SUMMARY)

    expect(replay.container.innerHTML).toBe(liveMarkup)
  })
})
