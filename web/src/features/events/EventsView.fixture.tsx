import { SAMPLE_EVENTS } from '@components/composite/dataTable/sampleEvents'
import { ALL_FILTER_VALUE } from '@components/composite/controls/inputs/consts'
import { EventsView } from './EventsView'
import { NO_FILTERS } from './consts'
import type { EventsViewProps } from './EventsView'

const props: EventsViewProps = {
  events: { kind: 'ready', data: SAMPLE_EVENTS },
  visibleEvents: [...SAMPLE_EVENTS].reverse(),
  filters: NO_FILTERS,
  options: {
    action: ['ALLOW', 'BLOCK', 'EXPIRE', 'LOAD'],
    project: ['angry-bear'],
    session: ['a1b2c3d4'],
    agent: ['claude'],
    tool: ['Edit', 'Skill'],
    skill: ['go-coding-standards'],
  },
  confirmingClear: false,
  clearing: false,
  clearError: undefined,
  onFilterChange: () => {},
  onClearRequest: () => {},
  onClearConfirm: () => {},
  onClearCancel: () => {},
}

export default {
  Default: <EventsView {...props} />,
  Filtered: (
    <EventsView
      {...props}
      filters={{ ...NO_FILTERS, action: 'BLOCK' }}
      visibleEvents={SAMPLE_EVENTS.filter((event) => event.isBlock)}
    />
  ),
  NoMatch: (
    <EventsView {...props} visibleEvents={[]} filters={{ ...NO_FILTERS, tool: ALL_FILTER_VALUE }} />
  ),
  ConfirmingClear: <EventsView {...props} confirmingClear />,
  ClearFailed: <EventsView {...props} clearError="clearing events: permission denied" />,
  Empty: <EventsView {...props} events={{ kind: 'ready', data: [] }} visibleEvents={[]} />,
  Loading: <EventsView {...props} events={{ kind: 'loading' }} visibleEvents={[]} />,
  Error: (
    <EventsView
      {...props}
      events={{ kind: 'error', message: 'reading events: permission denied' }}
      visibleEvents={[]}
    />
  ),
}
