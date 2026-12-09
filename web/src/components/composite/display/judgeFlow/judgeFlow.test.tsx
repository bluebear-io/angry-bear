import { render, screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { FlowGraphView, LiveFeedView, buildFlowState, modelName, sessionLabel } from '.'
import {
  DOCS_CHECKER,
  DOCS_FILES,
  ERRORS_CHECKER,
  ERRORS_FILES,
  ERROR_MESSAGE,
  ERROR_SUMMARY,
  ERROR_VERDICT_EVENTS,
  MID_RUN_EVENT_COUNT,
  PARENT_RUNNING_EVENT_COUNT,
  PARENT_SAYS,
  READ_ERROR_SUMMARY,
  REFUSED_SUMMARY,
  REFUSED_VERDICT,
  RUNNING_SUMMARY,
  SAMPLE_RUN_EVENTS,
  SAMPLE_JUDGE_MODELS,
  SAMPLE_RUN_META,
  TESTS_CHECKER,
  TESTS_FILES,
  TOP,
  UNREADABLE_REASON,
  WARNING_ONLY_EVENTS,
  WARNING_ONLY_SUMMARY,
} from './sampleRun'
import { flowWires } from './wires'
import type { RunEvent, RunMeta, RunSummary } from '@api/apiTypes'

const flow = (
  events: RunEvent[],
  summary: RunSummary = RUNNING_SUMMARY,
  meta: RunMeta = SAMPLE_RUN_META
) => (
  <FlowGraphView
    state={buildFlowState(meta, events)}
    summary={summary}
    checkerModel={sessionLabel(
      modelName(SAMPLE_JUDGE_MODELS, meta.checkerModel),
      meta.checkerEffort
    )}
    parentModel={sessionLabel(modelName(SAMPLE_JUDGE_MODELS, meta.parentModel), meta.parentEffort)}
  />
)

const renderFlow = (events: RunEvent[], summary?: RunSummary) => render(flow(events, summary))

const node = (name: string) => screen.getByRole('region', { name })

const status = (name: string) => node(name).getAttribute('data-status')

const animatedWires = (container: HTMLElement) =>
  Array.from(container.querySelectorAll('[data-animated="true"]'), (wire) =>
    wire.getAttribute('data-wire')
  ).sort()

describe('judge flow tree', () => {
  it('draws the root, each checker with its files, the parent and the verdict', () => {
    renderFlow(SAMPLE_RUN_EVENTS, REFUSED_SUMMARY)

    expect(node('Root judge')).toBeInTheDocument()
    const checkers = within(screen.getByRole('list', { name: 'Checkers' })).getAllByRole('region')
    expect(checkers.map((checker) => checker.getAttribute('aria-label'))).toEqual([
      ERRORS_CHECKER,
      TESTS_CHECKER,
      DOCS_CHECKER,
    ])
    for (const [name, files] of [
      [ERRORS_CHECKER, ERRORS_FILES],
      [TESTS_CHECKER, TESTS_FILES],
      [DOCS_CHECKER, DOCS_FILES],
    ] as const) {
      const list = screen.getByRole('list', { name: `${name} files` })
      expect(
        within(list)
          .getAllByRole('listitem')
          .map((item) => item.textContent)
      ).toEqual(files)
    }
    expect(
      within(node(ERRORS_CHECKER)).getByText('Sonnet 5.5 · low checker · 2 files')
    ).toBeInTheDocument()
    expect(within(node(ERRORS_CHECKER)).getByText('$0.12 · 13 s')).toBeInTheDocument()
    expect(node('Parent judge · verdict')).toHaveTextContent('Opus 5.5 · high · weighs findings')
    expect(screen.getByRole('region', { name: 'Verdict' })).toBeInTheDocument()
  })

  it('shows each checker as waiting, checking or done from the events so far', () => {
    renderFlow(SAMPLE_RUN_EVENTS.slice(0, MID_RUN_EVENT_COUNT))

    expect(status(ERRORS_CHECKER)).toBe('running')
    expect(within(node(ERRORS_CHECKER)).getByText('checking')).toBeInTheDocument()
    expect(status(TESTS_CHECKER)).toBe('done')
    expect(within(node(TESTS_CHECKER)).getByText('pass')).toBeInTheDocument()
    expect(status(DOCS_CHECKER)).toBe('waiting')
    expect(status('Parent judge · verdict')).toBe('waiting')
  })

  it('animates a wire only while the session it feeds runs', () => {
    const { container, rerender } = renderFlow(SAMPLE_RUN_EVENTS.slice(0, MID_RUN_EVENT_COUNT))

    // Only the errors checker runs: the split's stem and bus, and its own drop.
    expect(animatedWires(container)).toEqual(['split-bus-0', 'split-drop-0', 'split-stem'])

    rerender(flow(SAMPLE_RUN_EVENTS.slice(0, PARENT_RUNNING_EVENT_COUNT)))
    expect(animatedWires(container)).toEqual([
      'merge-bus-0',
      'merge-drop-0',
      'merge-drop-1',
      'merge-drop-2',
      'merge-stem',
    ])

    rerender(flow(SAMPLE_RUN_EVENTS, REFUSED_SUMMARY))
    expect(animatedWires(container)).toEqual([])
  })

  it('pops a checker finding as its bubble, in its severity, once its event arrives', () => {
    const findingIndex = SAMPLE_RUN_EVENTS.findIndex((event) => event.type === 'finding')
    const { rerender } = renderFlow(SAMPLE_RUN_EVENTS.slice(0, findingIndex))
    expect(screen.queryByText(new RegExp(READ_ERROR_SUMMARY))).not.toBeInTheDocument()

    rerender(flow(SAMPLE_RUN_EVENTS.slice(0, findingIndex + 1)))

    const bubble = screen.getByRole('status', { name: `${ERRORS_CHECKER} says` })
    expect(bubble).toHaveTextContent(`config.go:11 ${READ_ERROR_SUMMARY}`)
    expect(bubble).toHaveAttribute('data-tone', 'block')
    const findings = screen.getByRole('list', { name: `${ERRORS_CHECKER} findings` })
    expect(within(findings).getByText('block')).toBeInTheDocument()
  })

  it("never shows the judge's own patch path, only repository files it reads", () => {
    renderFlow(SAMPLE_RUN_EVENTS.slice(0, 5))
    expect(screen.getByRole('status', { name: `${ERRORS_CHECKER} says` })).toHaveTextContent(
      'Reading config.go'
    )
    expect(screen.queryByRole('status', { name: `${TESTS_CHECKER} says` })).not.toBeInTheDocument()

    renderFlow(SAMPLE_RUN_EVENTS.slice(0, PARENT_RUNNING_EVENT_COUNT))
    expect(document.body).not.toHaveTextContent('.patch')
  })

  it('shows what the parent judge says and its own cost', () => {
    renderFlow(SAMPLE_RUN_EVENTS, REFUSED_SUMMARY)

    const parent = node('Parent judge · verdict')
    expect(screen.getByRole('status', { name: 'Parent judge · verdict says' })).toHaveTextContent(
      PARENT_SAYS
    )
    // The run's total, $0.83, less the checkers' $0.30.
    expect(within(parent).getByText('$0.54 · 16 s')).toBeInTheDocument()
  })

  it('lists every violation of a refused verdict with its severity, file:line, skill, rule and why', () => {
    renderFlow(SAMPLE_RUN_EVENTS, REFUSED_SUMMARY)

    const verdict = screen.getByRole('region', { name: 'Verdict' })
    expect(within(verdict).getByText('Push refused · 2 blocks, 1 warning')).toBeInTheDocument()
    expect(verdict).toHaveAttribute('data-outcome', 'refused')
    const rows = within(verdict).getAllByRole('listitem')
    expect(rows.map((row) => row.firstElementChild?.textContent)).toEqual([
      'block',
      'block',
      'warn',
    ])
    for (const [index, violation] of (REFUSED_VERDICT.violations ?? []).entries()) {
      const row = within(rows[index])
      expect(row.getByText(`${violation.file}:${violation.line}`)).toBeInTheDocument()
      expect(row.getByText(violation.skill)).toBeInTheDocument()
      expect(row.getByText(violation.rule)).toBeInTheDocument()
      expect(row.getByText(violation.why)).toBeInTheDocument()
    }
  })

  it('tags a violation by what the server says refuses, not by the severity the model wrote', () => {
    const summary = { ...REFUSED_SUMMARY, blocking: 1, warnings: 2, refusing: [1] }
    renderFlow(SAMPLE_RUN_EVENTS, summary)

    const rows = within(screen.getByRole('region', { name: 'Verdict' })).getAllByRole('listitem')
    expect(rows.map((row) => row.firstElementChild?.textContent)).toEqual(['warn', 'block', 'warn'])
  })

  it('calls a fail with only warnings a pass with warnings, not a refusal', () => {
    renderFlow(WARNING_ONLY_EVENTS, WARNING_ONLY_SUMMARY)

    const verdict = screen.getByRole('region', { name: 'Verdict' })
    expect(within(verdict).getByText('Passed with 1 warning')).toBeInTheDocument()
    expect(verdict).toHaveAttribute('data-outcome', 'warned')
  })

  it('marks a checker that gave no readable verdict as failed, and shows the error', () => {
    renderFlow(ERROR_VERDICT_EVENTS, ERROR_SUMMARY)

    expect(status(TESTS_CHECKER)).toBe('failed')
    expect(within(node(TESTS_CHECKER)).getByText(UNREADABLE_REASON)).toBeInTheDocument()
    const verdict = screen.getByRole('region', { name: 'Verdict' })
    expect(within(verdict).getByText('Judge error')).toBeInTheDocument()
    expect(within(verdict).getByText(ERROR_MESSAGE)).toBeInTheDocument()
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
    render(flow(events, RUNNING_SUMMARY, meta))

    const [first, second] = screen.getAllByRole('region', { name: ERRORS_CHECKER })
    expect(first).toHaveAttribute('data-status', 'waiting')
    expect(second).toHaveAttribute('data-status', 'running')
    expect(screen.getAllByRole('status', { name: `${ERRORS_CHECKER} says` })).toHaveLength(1)
  })

  it('keeps a parent violation only on the aspect checker that found it, whatever path form it uses', () => {
    const files = [{ path: 'config.go', skills: ['errors-wrapped'] }]
    const aspect = (name: string) => ({
      skill: 'errors-wrapped',
      aspect: { skill: 'errors-wrapped', name, text: '' },
      files,
    })
    const meta: RunMeta = {
      ...SAMPLE_RUN_META,
      checkers: [aspect('errors: ignored'), aspect('errors: wrap')],
    }
    const at = SAMPLE_RUN_META.started
    const found = (index: number, file: string, line: number): RunEvent => ({
      type: 'finding',
      at,
      checkerIndex: index,
      file,
      line,
      severity: 'block',
      summary: `finding at ${line}`,
    })
    const events: RunEvent[] = [
      // Model paths: a ./ prefix and an absolute path in the checkout.
      found(0, './config.go', 11),
      found(1, `${TOP}/config.go`, 20),
      {
        type: 'verdict',
        at,
        verdict: {
          verdict: 'fail',
          // The parent's violations name no aspect, in yet another path form.
          violations: [
            { file: 'b/config.go', line: 11, skill: 'errors-wrapped', rule: 'r', why: 'w' },
          ],
        },
      },
    ]
    const [ignored, wrap] = buildFlowState(meta, events).checkers

    expect(ignored.findings).toEqual([
      expect.objectContaining({ file: 'config.go', dropped: false }),
    ])
    expect(wrap.findings).toEqual([expect.objectContaining({ file: 'config.go', dropped: true })])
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

describe('live feed', () => {
  it('lists every run event, newest first, with its time, who and what', () => {
    const state = buildFlowState(SAMPLE_RUN_META, SAMPLE_RUN_EVENTS)
    render(<LiveFeedView items={state.feed} started={SAMPLE_RUN_META.started} live={false} />)

    const items = within(screen.getByRole('complementary', { name: 'Live feed' })).getAllByRole(
      'listitem'
    )
    expect(items).toHaveLength(SAMPLE_RUN_EVENTS.length)
    expect(items[0]).toHaveTextContent('0:34parent judge Verdict: fail, 3 violations.')
    expect(items.at(-1)).toHaveTextContent(`0:00${ERRORS_CHECKER} starts on 2 files`)
    expect(items.findLast((item) => item.textContent?.includes('the change'))).toHaveTextContent(
      `${ERRORS_CHECKER} Reading the change`
    )
  })
})

describe('flow wires', () => {
  const box = (x: number, top: number, bottom: number) => ({ x, top, bottom })

  it('meets every node, joining wrapped rows through the gutters', () => {
    const layout = {
      width: 600,
      root: box(300, 0, 60),
      // Two rows: three checkers, then one.
      checkers: [box(100, 100, 240), box(300, 100, 200), box(500, 100, 220), box(300, 300, 400)],
      parent: box(300, 460, 520),
    }
    const wires = flowWires(layout, ['running', 'done', 'done', 'waiting'], 'waiting')
    const byId = Object.fromEntries(wires.map((wire) => [wire.id, wire]))

    for (const [index, checker] of layout.checkers.entries()) {
      expect(byId[`split-drop-${index}`]).toMatchObject({
        x1: checker.x,
        x2: checker.x,
        y2: checker.top,
      })
      expect(byId[`merge-drop-${index}`]).toMatchObject({ x1: checker.x, y1: checker.bottom })
    }
    expect(byId['split-stem']).toMatchObject({ x1: 300, y1: 60 })
    expect(byId['merge-stem']).toMatchObject({ x1: 300, y2: 460 })
    // The second row is fed from the left gutter, and drains to the right one.
    expect(byId['split-trunk']).toMatchObject({
      x1: 6,
      y1: byId['split-bus-0'].y1,
      y2: byId['split-bus-1'].y1,
    })
    expect(byId['split-bus-1']).toMatchObject({ x1: 6, x2: 300 })
    expect(byId['merge-trunk']).toMatchObject({
      x1: 594,
      y1: byId['merge-bus-0'].y1,
      y2: byId['merge-bus-1'].y1,
    })
    // A row's buses run in the gap between rows, clear of both.
    expect(byId['merge-bus-0'].y1).toBeGreaterThan(240)
    expect(byId['split-bus-1'].y1).toBeLessThan(300)
    expect(byId['merge-bus-0'].y1).toBeLessThan(byId['split-bus-1'].y1)
  })
})

describe('model name', () => {
  it('names a listed model and shows any other id as recorded', () => {
    expect(modelName(SAMPLE_JUDGE_MODELS, 'claude-opus-5-5')).toBe('Opus 5.5')
    expect(modelName(SAMPLE_JUDGE_MODELS, 'sonnet')).toBe('sonnet')
    expect(modelName(SAMPLE_JUDGE_MODELS, undefined)).toBeUndefined()
  })
})

describe('session label', () => {
  it('names the model and effort, or what an older run recorded', () => {
    expect(sessionLabel('opus', 'medium')).toBe('opus · medium')
    expect(sessionLabel('sonnet', undefined)).toBe('sonnet')
    expect(sessionLabel(undefined, undefined)).toBeUndefined()
  })
})
