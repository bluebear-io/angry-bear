import { Text } from '@components/base/Text'
import { DataTableView } from '@components/composite/dataTable/DataTableView'
import { TruncationTooltipCell } from '@components/composite/dataTable/TruncationTooltipCell'
import { cn } from '@shared/utils/cn'
import { eventToneClass } from './eventTone'
import type { ColumnSpec } from '@components/composite/dataTable/types'
import type { AngerEvent } from '@api/apiTypes'

export type EventsTableVariant = 'full' | 'compact'

export type EventsTableViewProps = {
  events: AngerEvent[]
  variant: EventsTableVariant
}

const textCell = (pick: (event: AngerEvent) => string) => (event: AngerEvent) => (
  <TruncationTooltipCell content={pick(event)} className={eventToneClass(event)} />
)

const actionCell = (event: AngerEvent) => (
  <Text as="span" variant="bodySmall" weight="semibold" className={cn(eventToneClass(event))}>
    {event.action}
  </Text>
)

const column = (
  id: string,
  header: string,
  width: ColumnSpec<AngerEvent>['width'],
  pick: (event: AngerEvent) => string,
  flex = false
): ColumnSpec<AngerEvent> => ({ id, header, width, flex, render: textCell(pick) })

const FULL_COLUMNS: ColumnSpec<AngerEvent>[] = [
  column('time', 'Time', 'sm', (event) => event.time),
  { id: 'action', header: 'Action', width: 'sm', render: actionCell },
  column('project', 'Project', 'md', (event) => event.project),
  column('session', 'Sess', 'sm', (event) => event.session),
  column('agent', 'Agent', 'sm', (event) => event.agent),
  column('tool', 'Tool', 'sm', (event) => event.tool),
  column('skill', 'Skill', 'md', (event) => event.skill),
  column('path', 'Path', 'lg', (event) => event.path, true),
]

const COMPACT_COLUMNS: ColumnSpec<AngerEvent>[] = [
  column('time', 'Time', 'sm', (event) => event.time),
  { id: 'action', header: 'Action', width: 'sm', render: actionCell },
  column('tool', 'Tool', 'sm', (event) => event.tool),
  column('skill', 'Skill', 'md', (event) => event.skill),
  column('path', 'Path', 'lg', (event) => event.path, true),
]

const COLUMNS_BY_VARIANT: Record<EventsTableVariant, ColumnSpec<AngerEvent>[]> = {
  full: FULL_COLUMNS,
  compact: COMPACT_COLUMNS,
}

const eventKey = (event: AngerEvent, index: number) => `${event.at ?? event.time}-${index}`

export const EventsTableView = ({ events, variant }: EventsTableViewProps) => (
  <DataTableView columns={COLUMNS_BY_VARIANT[variant]} rows={events} getRowKey={eventKey} />
)
