import { render, screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import {
  OVERRIDDEN_SUMMARY,
  REFUSED_SUMMARY,
  SAMPLE_RUN_META,
} from '@components/composite/display/judgeFlow/sampleRun'
import { FixtureRouter } from '@test/fixtureRouter'
import { JudgeRunsView } from './JudgeRunsView'

describe('judge runs', () => {
  it("shows each run's total cost, parent judge included", async () => {
    render(
      <FixtureRouter>
        <JudgeRunsView
          runs={{
            kind: 'ready',
            data: [
              {
                ...SAMPLE_RUN_META,
                project: 'github.com/bluebear-io/angry-bear',
                summary: { ...REFUSED_SUMMARY, totalCost: 0.62 },
              },
            ],
          }}
          showProject={false}
          projectNames={{}}
        />
      </FixtureRouter>
    )

    const headers = (await screen.findAllByRole('columnheader')).map((cell) => cell.textContent)
    const costColumn = headers.indexOf('Total cost')
    expect(costColumn).toBeGreaterThanOrEqual(0)
    const [row] = screen.getAllByRole('row').slice(1)
    expect(within(row).getAllByRole('cell')[costColumn]).toHaveTextContent('$0.62')
  })

  it('marks a push let through with the override option as overridden, not refused', async () => {
    render(
      <FixtureRouter>
        <JudgeRunsView
          runs={{
            kind: 'ready',
            data: [
              {
                ...SAMPLE_RUN_META,
                checkers: null,
                project: 'github.com/bluebear-io/angry-bear',
                summary: OVERRIDDEN_SUMMARY,
              },
            ],
          }}
          showProject={false}
          projectNames={{}}
        />
      </FixtureRouter>
    )

    const headers = (await screen.findAllByRole('columnheader')).map((cell) => cell.textContent)
    const verdictColumn = headers.indexOf('Verdict')
    const [row] = screen.getAllByRole('row').slice(1)
    const verdict = within(row).getAllByRole('cell')[verdictColumn]
    expect(verdict.querySelector('[data-slot="badge"]')).toHaveTextContent('overridden')
  })
})
