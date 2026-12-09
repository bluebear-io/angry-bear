import { render, screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { buildFlowState } from '@components/composite/display/judgeFlow'
import {
  MID_RUN_EVENT_COUNT,
  ROOT_ONLY_EVENTS,
  ROOT_ONLY_META,
  ROOT_ONLY_RUNNING_EVENT_COUNT,
  ROOT_ONLY_SAYS,
  ROOT_ONLY_SUMMARY,
  RUNNING_SUMMARY,
  SAMPLE_RUN_EVENTS,
  SAMPLE_RUN_META,
} from '@components/composite/display/judgeFlow/sampleRun'
import { FixtureRouter } from '@test/fixtureRouter'
import { JudgeFlowView } from './JudgeFlowView'

describe('judge run page', () => {
  it("names the push, its project and what it covers, and counts a running run's cost from its checkers", async () => {
    render(
      <FixtureRouter>
        <JudgeFlowView
          run={{
            kind: 'ready',
            data: {
              meta: SAMPLE_RUN_META,
              flow: buildFlowState(
                SAMPLE_RUN_META,
                SAMPLE_RUN_EVENTS.slice(0, MID_RUN_EVENT_COUNT)
              ),
              // The stream sends a running run's summary only with its verdict.
              summary: { ...RUNNING_SUMMARY, totalCost: 0 },
              projectName: 'acme/api',
              checkerSession: 'Sonnet 5.5 · low',
              parentSession: 'Opus 5.5 · high',
            },
          }}
          elapsedSeconds={75}
          onOpenChecker={() => {}}
        />
      </FixtureRouter>
    )

    expect(
      await screen.findByRole('heading', { name: 'git push · feature/read-config' })
    ).toBeInTheDocument()
    expect(screen.getByText('Checking')).toBeInTheDocument()
    expect(
      screen.getByText('acme/api · session demo-jud · 5 files changed · 3 skills cover them')
    ).toBeInTheDocument()
    expect(screen.getByText('1:15')).toBeInTheDocument()
    expect(screen.getByText('$0.08')).toBeInTheDocument()
    expect(screen.queryByText(/Context files missing/)).not.toBeInTheDocument()
  })

  it('lists the picked context files the root judge did not find', async () => {
    render(
      <FixtureRouter>
        <JudgeFlowView
          run={{
            kind: 'ready',
            data: {
              meta: { ...SAMPLE_RUN_META, contextMissing: ['docs/gone.md', 'notes/old.md'] },
              flow: buildFlowState(SAMPLE_RUN_META, SAMPLE_RUN_EVENTS),
              summary: RUNNING_SUMMARY,
              projectName: 'acme/api',
              checkerSession: undefined,
              parentSession: undefined,
            },
          }}
          elapsedSeconds={75}
          onOpenChecker={() => {}}
        />
      </FixtureRouter>
    )

    expect(
      await screen.findByText('Context files missing: docs/gone.md, notes/old.md')
    ).toBeInTheDocument()
  })

  it('draws a root-only run as the root straight to the parent, with no checkers', async () => {
    const page = (events: typeof ROOT_ONLY_EVENTS, summary: typeof ROOT_ONLY_SUMMARY) => (
      <FixtureRouter>
        <JudgeFlowView
          run={{
            kind: 'ready',
            data: {
              meta: ROOT_ONLY_META,
              flow: buildFlowState(ROOT_ONLY_META, events),
              summary,
              projectName: 'acme/api',
              checkerSession: undefined,
              parentSession: 'Opus 5.5 · high',
            },
          }}
          elapsedSeconds={14}
          onOpenChecker={() => {}}
        />
      </FixtureRouter>
    )
    // The fixture router keeps the children it mounted with, so each state renders anew.
    const running = render(
      page(ROOT_ONLY_EVENTS.slice(0, ROOT_ONLY_RUNNING_EVENT_COUNT), {
        ...RUNNING_SUMMARY,
        totalCost: 0,
      })
    )

    expect(await screen.findByText('Judging')).toBeInTheDocument()
    expect(
      screen.getByText(
        'acme/api · session demo-jud · root judge only: no files are mapped to skills'
      )
    ).toBeInTheDocument()
    expect(screen.getByRole('region', { name: 'Root judge' })).toBeInTheDocument()
    const parent = screen.getByRole('region', { name: 'Parent judge · verdict' })
    expect(parent).toHaveTextContent('judges the push against the instruction files')
    expect(screen.getByRole('status', { name: 'Parent judge · verdict says' })).toHaveTextContent(
      ROOT_ONLY_SAYS
    )
    expect(screen.queryByRole('list', { name: 'Checkers' })).not.toBeInTheDocument()
    expect(screen.queryByText('This run has no checkers.')).not.toBeInTheDocument()
    expect(
      screen.getByText('Not judged: generated or lock files: package-lock.json, gen/api.go')
    ).toBeInTheDocument()
    const wires = Array.from(running.container.querySelectorAll('[data-wire]'), (wire) => [
      wire.getAttribute('data-wire'),
      wire.getAttribute('data-animated'),
    ])
    expect(wires).toEqual([['root-stem', 'true']])

    running.unmount()
    render(page(ROOT_ONLY_EVENTS, ROOT_ONLY_SUMMARY))
    expect(await screen.findByText('Passed')).toBeInTheDocument()
    expect(screen.getByText('$0.41')).toBeInTheDocument()
    expect(
      within(screen.getByRole('region', { name: 'Parent judge · verdict' })).getByText(
        '$0.41 · 14 s'
      )
    ).toBeInTheDocument()
  })
})
