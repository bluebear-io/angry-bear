import { createFileRoute } from '@tanstack/react-router'
import { SkillDetailController } from '@features/skills/skillDetail/SkillDetailController'

type SkillDetailSearch = { project?: string }

const SkillDetailRoute = () => {
  const { name } = Route.useParams()
  const { project } = Route.useSearch()
  return <SkillDetailController name={name} project={project} />
}

export const Route = createFileRoute('/skills/$name')({
  // The project whose skill scan the page reads the skill file from.
  validateSearch: (search: Record<string, unknown>): SkillDetailSearch =>
    typeof search.project === 'string' ? { project: search.project } : {},
  component: SkillDetailRoute,
})
