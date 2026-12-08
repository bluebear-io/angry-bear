import { createFileRoute } from '@tanstack/react-router'
import { JudgeRunsController } from '@features/judge/runs/JudgeRunsController'

export const Route = createFileRoute('/judge/')({ component: JudgeRunsController })
