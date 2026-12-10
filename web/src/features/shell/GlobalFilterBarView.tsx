import type { ReactNode } from 'react'
import { Text } from '@components/base/Text'
import { FilterSelectView } from '@components/composite/controls/inputs/FilterSelectView'
import { RANGE_OPTIONS } from './consts'
import type { FilterOption } from '@components/composite/controls/inputs/FilterSelectView'

export type GlobalFilterBarViewProps = {
  project: string
  projectOptions: FilterOption[]
  agent: string
  agentOptions: FilterOption[]
  range: string
  badges: ReactNode
  // The compact bear and its anger bar, at the header's end.
  bear: ReactNode
  errorMessage: string | undefined
  onProjectChange: (value: string) => void
  onAgentChange: (value: string) => void
  onRangeChange: (value: string) => void
}

export const GlobalFilterBarView = ({
  project,
  projectOptions,
  agent,
  agentOptions,
  range,
  badges,
  bear,
  errorMessage,
  onProjectChange,
  onAgentChange,
  onRangeChange,
}: GlobalFilterBarViewProps) => (
  <div className="bg-background flex flex-col gap-2 border-b px-6 py-3">
    <div className="flex flex-wrap items-end gap-4">
      <FilterSelectView
        id="global-filter-project"
        label="Project"
        value={project}
        options={projectOptions}
        allLabel="All projects"
        triggerClassName="w-56"
        onChange={onProjectChange}
      />
      <FilterSelectView
        id="global-filter-agent"
        label="Agent"
        value={agent}
        options={agentOptions}
        allLabel="All agents"
        onChange={onAgentChange}
      />
      <FilterSelectView
        id="global-filter-range"
        label="Time range"
        value={range}
        options={[...RANGE_OPTIONS]}
        triggerClassName="w-40"
        onChange={onRangeChange}
      />
      <div className="ml-auto flex items-center gap-6">
        {badges}
        {bear}
      </div>
    </div>
    {errorMessage && (
      <Text variant="caption" color="destructive" role="alert">
        {errorMessage}
      </Text>
    )}
  </div>
)
