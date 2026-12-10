import { createFileRoute } from '@tanstack/react-router'
import { EventsController } from '@features/events/EventsController'

export const Route = createFileRoute('/events')({ component: EventsController })
