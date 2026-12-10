import { useMemo } from 'react'
import { useGetAgentsQuery, useGetProjectsQuery } from '@api/apiLogic'
import { useGlobalFilters } from '@shared/hooks/useGlobalFilters'
import { logger } from '@shared/utils/logger'
import { errorMessage } from '@shared/utils/queryState'
import { AgentBadgesView } from './AgentBadgesView'
import { AGENTS_POLL_MS } from './consts'
import { GlobalFilterBarView } from './GlobalFilterBarView'
import { HeaderBearController } from './HeaderBearController'
import {
  agentBadges,
  agentOptions,
  fromSelectValue,
  isTimeRange,
  projectOptions,
  toSelectValue,
} from './utils'

export const GlobalFilterBarController = () => {
  const projects = useGetProjectsQuery()
  // Live means a hook in the last 15 minutes: refetch so a badge does not go stale.
  const agents = useGetAgentsQuery(undefined, { pollingInterval: AGENTS_POLL_MS })
  const { filters, setProjects, setAgents, setRange } = useGlobalFilters()

  const projectChoices = useMemo(() => projectOptions(projects.data ?? []), [projects.data])
  const agentChoices = useMemo(() => agentOptions(agents.data ?? []), [agents.data])
  // Idle times are as of the fetch that reported them.
  const badges = useMemo(
    () => agentBadges(agents.data ?? [], agents.fulfilledTimeStamp ?? 0),
    [agents.data, agents.fulfilledTimeStamp]
  )

  const handleRangeChange = (value: string) => {
    if (!isTimeRange(value)) {
      logger.error('Unknown time range', value)
      return
    }
    setRange(value)
  }

  const failure = projects.error ?? agents.error

  return (
    <GlobalFilterBarView
      project={toSelectValue(filters.projects)}
      projectOptions={projectChoices}
      agent={toSelectValue(filters.agents)}
      agentOptions={agentChoices}
      range={filters.range}
      badges={<AgentBadgesView badges={badges} />}
      bear={<HeaderBearController />}
      errorMessage={failure ? errorMessage(failure) : undefined}
      onProjectChange={(value) => setProjects(fromSelectValue(value))}
      onAgentChange={(value) => setAgents(fromSelectValue(value))}
      onRangeChange={handleRangeChange}
    />
  )
}
