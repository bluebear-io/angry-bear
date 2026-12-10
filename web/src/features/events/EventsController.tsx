import { useMemo, useState } from 'react'
import { useClearEventsMutation, useGetEventsQuery } from '@api/apiLogic'
import { useGlobalFilters } from '@shared/hooks/useGlobalFilters'
import { errorMessage, toQueryState } from '@shared/utils/queryState'
import { EventsView } from './EventsView'
import { NO_FILTERS } from './consts'
import { filterEvents, optionsByColumn } from './utils'
import type { EventFilterColumn, EventFilters } from './types'

export const EventsController = () => {
  const { queryArg } = useGlobalFilters()
  const events = useGetEventsQuery(queryArg)
  const [clearEvents, clearState] = useClearEventsMutation()
  const [filters, setFilters] = useState<EventFilters>(NO_FILTERS)
  const [confirmingClear, setConfirmingClear] = useState(false)

  const eventsState = useMemo(
    () => toQueryState(events.data, [events.error]),
    [events.data, events.error]
  )
  const options = useMemo(() => optionsByColumn(events.data ?? []), [events.data])
  const visibleEvents = useMemo(
    () => filterEvents(events.data ?? [], filters),
    [events.data, filters]
  )

  const handleFilterChange = (column: EventFilterColumn, value: string) =>
    setFilters((current) => ({ ...current, [column]: value }))

  const handleClearRequest = () => {
    clearState.reset()
    setConfirmingClear(true)
  }

  const handleClearConfirm = () => {
    setConfirmingClear(false)
    clearEvents()
  }

  const handleClearCancel = () => setConfirmingClear(false)

  return (
    <EventsView
      events={eventsState}
      visibleEvents={visibleEvents}
      filters={filters}
      options={options}
      confirmingClear={confirmingClear}
      clearing={clearState.isLoading}
      clearError={clearState.isError ? errorMessage(clearState.error) : undefined}
      onFilterChange={handleFilterChange}
      onClearRequest={handleClearRequest}
      onClearConfirm={handleClearConfirm}
      onClearCancel={handleClearCancel}
    />
  )
}
