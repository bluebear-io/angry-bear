import { render, screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { FlowGraphView, buildFlowState } from '.'
import {
  ERRORS_CHECKER,
  ERROR_VERDICT_EVENTS,
  MID_RUN_EVENT_COUNT,
  REFUSED_VERDICT,
  SAMPLE_RUN_EVENTS,
  SAMPLE_RUN_META,
  TESTS_CHECKER,
  VIEWS_CHECKER,
  WRITE_ERROR_SUMMARY,
} from './sampleRun'
import type { RunEvent } from '@api/apiTypes'

const renderFlow = (events: RunEvent[]) =>
  render(<FlowGraphView state={buildFlowState(SAMPLE_RUN_META, events)} />)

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

    rerender(
      <FlowGraphView
        state={buildFlowState(SAMPLE_RUN_META, SAMPLE_RUN_EVENTS.slice(0, findingIndex + 1))}
      />
    )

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

    rerender(<FlowGraphView state={buildFlowState(SAMPLE_RUN_META, SAMPLE_RUN_EVENTS)} />)

    expect(animatedConnectors(container)).toBe(0)
  })

  it('lists every violation of a refused verdict', () => {
    renderFlow(SAMPLE_RUN_EVENTS)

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

  it('shows the reason of an error verdict', () => {
    renderFlow(ERROR_VERDICT_EVENTS)

    const verdict = screen.getByRole('region', { name: 'Verdict' })
    expect(within(verdict).getByText('Judge error')).toBeInTheDocument()
    expect(
      within(verdict).getByText(
        'no readable verdict from the checkers of go-coding-standards: tests after 63 s'
      )
    ).toBeInTheDocument()
  })

  it('shows the parent judge working on its own events', () => {
    const parentToolIndex = SAMPLE_RUN_EVENTS.findIndex((event) => event.checker === 'parent')
    renderFlow(SAMPLE_RUN_EVENTS.slice(0, parentToolIndex + 1))

    const parent = screen.getByRole('region', { name: 'Parent judge' })
    expect(within(parent).getByText('running')).toBeInTheDocument()
    expect(within(parent).getByText('Read internal/judge/job.go')).toBeInTheDocument()
  })

  it('replays a finished run into the same final view as following it live', () => {
    const live = renderFlow([])
    SAMPLE_RUN_EVENTS.forEach((_, index) =>
      live.rerender(
        <FlowGraphView
          state={buildFlowState(SAMPLE_RUN_META, SAMPLE_RUN_EVENTS.slice(0, index + 1))}
        />
      )
    )
    const liveMarkup = live.container.innerHTML
    live.unmount()

    const replay = renderFlow(SAMPLE_RUN_EVENTS)

    expect(replay.container.innerHTML).toBe(liveMarkup)
  })
})
