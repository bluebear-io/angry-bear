import { createFileRoute } from '@tanstack/react-router'
import { OverviewController } from '@features/overview/OverviewController'

export const Route = createFileRoute('/')({ component: OverviewController })
