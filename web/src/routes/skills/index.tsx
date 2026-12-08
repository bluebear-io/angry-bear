import { createFileRoute } from '@tanstack/react-router'
import { SkillsController } from '@features/skills/SkillsController'

export const Route = createFileRoute('/skills/')({ component: SkillsController })
