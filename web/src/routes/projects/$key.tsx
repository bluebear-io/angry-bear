import { createFileRoute } from '@tanstack/react-router'
import { ProjectDetailController } from '@features/projects/projectDetail/ProjectDetailController'

const ProjectDetailRoute = () => {
  const { key } = Route.useParams()
  return <ProjectDetailController projectKey={key} />
}

export const Route = createFileRoute('/projects/$key')({ component: ProjectDetailRoute })
