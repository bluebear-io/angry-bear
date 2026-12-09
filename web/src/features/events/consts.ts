import { ALL_FILTER_VALUE } from '@components/composite/controls/inputs/consts'
import type { EventFilterColumn, EventFilters } from './types'

export const FILTER_COLUMNS = [
  { id: 'action', label: 'Action' },
  { id: 'session', label: 'Session' },
  { id: 'tool', label: 'Tool' },
  { id: 'skill', label: 'Skill' },
] as const satisfies readonly { id: EventFilterColumn; label: string }[]

export const NO_FILTERS: EventFilters = {
  action: ALL_FILTER_VALUE,
  session: ALL_FILTER_VALUE,
  tool: ALL_FILTER_VALUE,
  skill: ALL_FILTER_VALUE,
}
