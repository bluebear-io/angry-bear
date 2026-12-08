import { ALL_FILTER_VALUE } from '@components/composite/controls/inputs/consts'
import { FILTER_COLUMNS } from './consts'
import type { AngerEvent } from '@api/apiTypes'
import type { EventFilterColumn, EventFilters } from './types'

export const uniqueValues = (events: AngerEvent[], column: EventFilterColumn): string[] =>
  [...new Set(events.map((event) => event[column]).filter((value) => value !== ''))].sort()

export const optionsByColumn = (events: AngerEvent[]): Record<EventFilterColumn, string[]> => ({
  action: uniqueValues(events, 'action'),
  project: uniqueValues(events, 'project'),
  session: uniqueValues(events, 'session'),
  agent: uniqueValues(events, 'agent'),
  tool: uniqueValues(events, 'tool'),
  skill: uniqueValues(events, 'skill'),
})

// The event cache is oldest first; the log shows the newest first.
export const filterEvents = (events: AngerEvent[], filters: EventFilters): AngerEvent[] =>
  events
    .filter((event) =>
      FILTER_COLUMNS.every(
        ({ id }) => filters[id] === ALL_FILTER_VALUE || event[id] === filters[id]
      )
    )
    .reverse()
