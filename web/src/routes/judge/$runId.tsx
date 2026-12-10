import { createFileRoute } from '@tanstack/react-router'
import { JudgeFlowController } from '@features/judge/flow/JudgeFlowController'

type JudgeRunSearch = { checker?: number }

const JudgeRunRoute = () => {
  const { runId } = Route.useParams()
  const { checker } = Route.useSearch()
  const navigate = Route.useNavigate()
  return (
    <JudgeFlowController
      runId={runId}
      openChecker={checker}
      onOpenChecker={(index) =>
        void navigate({ search: index === undefined ? {} : { checker: index } })
      }
    />
  )
}

export const Route = createFileRoute('/judge/$runId')({
  // The checker whose review drawer is open, so a refresh reopens it.
  validateSearch: (search: Record<string, unknown>): JudgeRunSearch =>
    typeof search.checker === 'number' && Number.isInteger(search.checker) && search.checker >= 0
      ? { checker: search.checker }
      : {},
  component: JudgeRunRoute,
})
