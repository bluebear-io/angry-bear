import { EventsTableView } from './EventsTableView'
import { SAMPLE_EVENTS } from './sampleEvents'

export default {
  Full: <EventsTableView events={SAMPLE_EVENTS} variant="full" />,
  Compact: <EventsTableView events={SAMPLE_EVENTS} variant="compact" />,
}
