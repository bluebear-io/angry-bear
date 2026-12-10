import { createFileRoute } from '@tanstack/react-router'
import { ProjectsController } from '@features/projects/ProjectsController'

export const Route = createFileRoute('/projects/')({ component: ProjectsController })
