import { ALL_FILTER_VALUE } from '@components/composite/controls/inputs/consts'
import type { AgentHealth, DetectedProject, TimeRange } from '@api/apiTypes'
import type { FilterOption } from '@components/composite/controls/inputs/FilterSelectView'
import type { AgentBadge } from './types'

const MINUTE_MS = 60_000

export const agentLabel = (agent: string): string =>
  agent === '' ? agent : agent[0].toUpperCase() + agent.slice(1)

// Go sends its zero time for an agent that never sent a hook.
const hookTime = (at: string): number | undefined => {
  const parsed = Date.parse(at)
  return Number.isNaN(parsed) || parsed <= 0 ? undefined : parsed
}

const idleFor = (sinceMs: number, now: number): string => {
  const minutes = Math.max(0, Math.floor((now - sinceMs) / MINUTE_MS))
  if (minutes < 60) return `${minutes}m`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `${hours}h`
  return `${Math.floor(hours / 24)}d`
}

export const agentBadges = (agents: AgentHealth[], now: number): AgentBadge[] =>
  agents.map((health): AgentBadge => {
    const name = agentLabel(health.agent)
    if (!health.installed)
      return { agent: health.agent, label: `${name} not installed`, status: 'missing' }
    if (health.live) return { agent: health.agent, label: `${name} live`, status: 'live' }
    const last = hookTime(health.lastHookAt)
    const label = last === undefined ? `${name} idle` : `${name} idle ${idleFor(last, now)}`
    return { agent: health.agent, label, status: 'idle' }
  })

export const projectOptions = (projects: DetectedProject[]): FilterOption[] =>
  projects.map((project) => ({
    value: project.key,
    label: project.skipped ? `${project.name} (skipped)` : project.name,
    disabled: project.skipped,
  }))

export const agentOptions = (agents: AgentHealth[]): FilterOption[] =>
  agents.map((health) => ({ value: health.agent, label: agentLabel(health.agent) }))

// The bar picks one value or everything; the state holds a list so the API
// can take several.
export const toSelectValue = (selected: string[]): string =>
  selected.length === 1 ? selected[0] : ALL_FILTER_VALUE

export const fromSelectValue = (value: string): string[] =>
  value === ALL_FILTER_VALUE ? [] : [value]

export const isTimeRange = (value: string): value is TimeRange => value === '24h' || value === '7d'
