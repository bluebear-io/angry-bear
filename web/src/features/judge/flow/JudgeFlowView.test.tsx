import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { buildFlowState } from '@components/composite/display/judgeFlow'
import {
  MID_RUN_EVENT_COUNT,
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
})
