import { createFileRoute } from '@tanstack/react-router'
import { SkillDetailController } from '@features/skills/skillDetail/SkillDetailController'

const SkillDetailRoute = () => {
  const { name } = Route.useParams()
  return <SkillDetailController name={name} />
}

export const Route = createFileRoute('/skills/$name')({ component: SkillDetailRoute })
