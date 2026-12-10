import { Button } from '@components/base/Button'
import { Text } from '@components/base/Text'
import { ConfirmBarView } from '@components/composite/controls/actions/ConfirmBarView'
import { FilterSelectView } from '@components/composite/controls/inputs/FilterSelectView'
import { EventsTableView } from '@components/composite/dataTable/EventsTableView'
import { PageHeaderView } from '@components/composite/display/PageHeaderView'
import { QueryStateView } from '@components/composite/display/QueryStateView'
import { StateMessageView } from '@components/composite/display/StateMessageView'
import { FILTER_COLUMNS } from './consts'
import type { AngerEvent } from '@api/apiTypes'
import type { QueryState } from '@shared/utils/queryState'
import type { EventFilterColumn, EventFilters } from './types'

export type EventsViewProps = {
  events: QueryState<AngerEvent[]>
  visibleEvents: AngerEvent[]
  filters: EventFilters
  options: Record<EventFilterColumn, string[]>
  confirmingClear: boolean
  clearing: boolean
  clearError: string | undefined
  onFilterChange: (column: EventFilterColumn, value: string) => void
  onClearRequest: () => void
  onClearConfirm: () => void
  onClearCancel: () => void
}

export const EventsView = ({
  events,
  visibleEvents,
  filters,
  options,
  confirmingClear,
  clearing,
  clearError,
  onFilterChange,
  onClearRequest,
  onClearConfirm,
  onClearCancel,
}: EventsViewProps) => {
  const renderFilters = () => (
    <div className="flex flex-wrap gap-4">
      {FILTER_COLUMNS.map(({ id, label }) => (
        <FilterSelectView
          key={id}
          id={`filter-${id}`}
          label={label}
          value={filters[id]}
          options={options[id].map((option) => ({ value: option, label: option }))}
          allLabel="All"
          onChange={(value) => onFilterChange(id, value)}
        />
      ))}
    </div>
  )

  const renderLog = () =>
    visibleEvents.length === 0 ? (
      <StateMessageView kind="empty" message="No matching events." />
    ) : (
      <EventsTableView events={visibleEvents} variant="full" showProject />
    )

  const renderBody = () => (
    <div className="flex flex-col gap-4">
      {renderFilters()}
      <Text variant="caption">
        {visibleEvents.length} of {events.kind === 'ready' ? events.data.length : 0} events
      </Text>
      {renderLog()}
    </div>
  )

  return (
    <div className="flex flex-col gap-4">
      <PageHeaderView
        title="Events"
        description="Hook activity of the projects and agents the filter selects, newest first."
        actions={
          <Button
            variant="outline"
            disabled={events.kind !== 'ready' || clearing || confirmingClear}
            onClick={onClearRequest}
          >
            Clear log
          </Button>
        }
      />
      {confirmingClear && (
        <ConfirmBarView
          message="Clear the event log for every project, not only the ones the filter shows? This cannot be undone."
          confirmLabel="Clear log"
          onConfirm={onClearConfirm}
          onCancel={onClearCancel}
        />
      )}
      {clearError && <StateMessageView kind="error" message={clearError} />}
      <QueryStateView
        state={events}
        loadingMessage="Loading events..."
        emptyMessage="No events yet. Hook activity will appear here."
        isEmpty={(items) => items.length === 0}
      >
        {renderBody}
      </QueryStateView>
    </div>
  )
}
