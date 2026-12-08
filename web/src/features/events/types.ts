export type EventFilterColumn = 'action' | 'project' | 'session' | 'agent' | 'tool' | 'skill'

export type EventFilters = Record<EventFilterColumn, string>
