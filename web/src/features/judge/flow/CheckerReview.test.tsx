import { useState } from 'react'
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { Provider } from 'react-redux'
import { describe, expect, it } from 'vitest'
import { snakeizeKeys } from '@api/utils/keys'
import { NO_DIFF_NOTE } from '@components/composite/display/judgeFlow'
import {
  DROPPED_FINDING_SUMMARY,
  REFUSED_SUMMARY,
  SAMPLE_RUN_EVENTS,
  SAMPLE_RUN_META,
  sampleRun,
  withDroppedFinding,
} from '@components/composite/display/judgeFlow/sampleRun'
import {
  IGNORED_ERROR_RULE,
  NO_DIFF_REVIEW,
  READ_ERROR_WHY,
  SAMPLE_REVIEW,
  WRAP_ERROR_RULE,
} from '@components/composite/display/judgeFlow/sampleReview'
import { makeStore } from '@store/store'
import { FixtureRouter } from '@test/fixtureRouter'
import { server } from '@test/server'
import { JudgeFlowController } from './JudgeFlowController'
import type { CheckerReview } from '@api/apiTypes'

const serveRun = (review: CheckerReview) =>
  server.use(
    http.get(`/api/judge/runs/${SAMPLE_RUN_META.id}`, () =>
      HttpResponse.json({
        data: snakeizeKeys(sampleRun(withDroppedFinding(SAMPLE_RUN_EVENTS), REFUSED_SUMMARY)),
      })
    ),
    http.get(`/api/judge/runs/${SAMPLE_RUN_META.id}/checkers/0`, () =>
      HttpResponse.json({ data: snakeizeKeys(review) })
    )
  )

// The route keeps the open checker in the URL; here it is plain state.
const Page = ({ initial }: { initial: number | undefined }) => {
  const [open, setOpen] = useState(initial)
  return (
    <JudgeFlowController runId={SAMPLE_RUN_META.id} openChecker={open} onOpenChecker={setOpen} />
  )
}

const renderPage = (initial?: number) =>
  render(
    <Provider store={makeStore()}>
      <FixtureRouter path={`/judge/${SAMPLE_RUN_META.id}`}>
        <Page initial={initial} />
      </FixtureRouter>
    </Provider>
  )

describe('checker review drawer', () => {
  it('opens from a checker card, like a pull request review of its files', async () => {
    serveRun(SAMPLE_REVIEW)
    renderPage()

    // The card and the drawer agree: the loader.go warning the parent judge
    // left out of its verdict is marked dropped and does not count.
    const card = await screen.findByRole('region', { name: 'errors-wrapped' })
    expect(within(card).getByText('2 blocks')).toBeInTheDocument()
    const cardFindings = screen.getByRole('list', { name: 'errors-wrapped findings' })
    const droppedOnCard = within(cardFindings).getByText(DROPPED_FINDING_SUMMARY).closest('li')
    expect(droppedOnCard).toHaveTextContent('dropped by the parent judge')

    fireEvent.click(await screen.findByRole('button', { name: 'Review errors-wrapped' }))
    const drawer = await screen.findByRole('dialog')
    expect(await within(drawer).findByText(/2 files · 1 failed · 1 passed/)).toBeInTheDocument()
    expect(
      within(drawer).getByText(/Sonnet 5\.5 · low checker · \$0\.12 · 13 s/)
    ).toBeInTheDocument()

    // The failed file is open, names what it violates, and shows each finding
    // under the line it names.
    const failed = within(drawer).getByRole('button', { name: 'config.go, failed' })
    expect(failed).toHaveAttribute('aria-expanded', 'true')
    expect(
      within(drawer).getByText(
        'Violates: Never ignore a returned error: assign it and handle it. · Wrap every returned error with context: fmt.Errorf("doing X:…'
      )
    ).toHaveAttribute('title', `${IGNORED_ERROR_RULE}\n${WRAP_ERROR_RULE}`)
    const comments = within(drawer).getByLabelText('Comments on config.go line 11')
    expect(comments.previousElementSibling).toHaveTextContent('data, _ := os.ReadFile(path)')
    const comment = within(comments).getByRole('article')
    expect(within(comment).getByText(IGNORED_ERROR_RULE).tagName).toBe('STRONG')
    expect(comment).toHaveTextContent(READ_ERROR_WHY)
    // A finding on a line outside the diff is a file comment.
    expect(
      within(within(drawer).getByLabelText('File comments on config.go')).getByText(
        'Wrap every returned error with context: fmt.Errorf("doing X:…'
      )
    ).toHaveAttribute('title', WRAP_ERROR_RULE)

    // The passed file starts collapsed; its dropped finding still sits under
    // its line, muted.
    const passed = within(drawer).getByRole('button', { name: 'internal/loader/loader.go, passed' })
    expect(passed).toHaveAttribute('aria-expanded', 'false')
    expect(within(drawer).getByText('0 findings · 1 dropped')).toBeInTheDocument()
    expect(within(drawer).queryByText('No issues against errors-wrapped')).not.toBeInTheDocument()
    fireEvent.click(passed)
    expect(within(drawer).getByText('No issues against errors-wrapped')).toBeInTheDocument()
    const droppedComment = within(
      within(drawer).getByLabelText('Comments on internal/loader/loader.go line 12')
    ).getByRole('article', { name: `Dropped finding: ${DROPPED_FINDING_SUMMARY}` })
    expect(droppedComment).toHaveTextContent('dropped by the parent judge')

    fireEvent.keyDown(drawer, { key: 'Escape' })
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())
  })

  it('reopens from the URL and says when an older run kept no diff', async () => {
    serveRun(NO_DIFF_REVIEW)
    renderPage(0)

    const drawer = await screen.findByRole('dialog')
    expect(await within(drawer).findByText(NO_DIFF_NOTE)).toBeInTheDocument()
    expect(within(drawer).getByLabelText('File comments on config.go')).toHaveTextContent(
      READ_ERROR_WHY
    )
    expect(within(drawer).queryByLabelText(/Comments on config.go line/)).not.toBeInTheDocument()
  })
})
