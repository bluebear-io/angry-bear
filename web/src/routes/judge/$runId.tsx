import { createFileRoute } from '@tanstack/react-router'
import { JudgeFlowController } from '@features/judge/flow/JudgeFlowController'

const JudgeRunRoute = () => {
  const { runId } = Route.useParams()
  return <JudgeFlowController runId={runId} />
}

export const Route = createFileRoute('/judge/$runId')({ component: JudgeRunRoute })
