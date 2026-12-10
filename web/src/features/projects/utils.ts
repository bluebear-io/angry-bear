import type { DetectedProject } from '@api/apiTypes'
import type { ProjectRow } from './types'

const MINUTE_MS = 60_000

export const buildProjectRows = (projects: DetectedProject[]): ProjectRow[] =>
  projects.map((project) => ({
    key: project.key,
    name: project.name,
    lastHookAt: project.lastHookAt,
    agents: Object.keys(project.agents).sort(),
    skillCount: project.skillCount,
    skipped: project.skipped,
  }))

// Go sends its zero time for a project that never sent a hook.
export const formatLastHook = (at: string, now: number): string => {
  const parsed = Date.parse(at)
  if (Number.isNaN(parsed) || parsed <= 0) return 'never'
  const minutes = Math.max(0, Math.floor((now - parsed) / MINUTE_MS))
  if (minutes < 1) return 'just now'
  if (minutes < 60) return `${minutes}m ago`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `${hours}h ago`
  return `${Math.floor(hours / 24)}d ago`
}
