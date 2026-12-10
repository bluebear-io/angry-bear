import { EventsTableView } from './EventsTableView'
import { SAMPLE_EVENTS } from './sampleEvents'

export default {
  Full: <EventsTableView events={SAMPLE_EVENTS} variant="full" showProject />,
  Compact: <EventsTableView events={SAMPLE_EVENTS} variant="compact" showProject={false} />,
  CompactWithProject: <EventsTableView events={SAMPLE_EVENTS} variant="compact" showProject />,
}
