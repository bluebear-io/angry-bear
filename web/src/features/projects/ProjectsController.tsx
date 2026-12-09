import { useEffect, useMemo, useState } from 'react'
import { useGetProjectsQuery, useSetProjectSkippedMutation } from '@api/apiLogic'
import { errorMessage, toQueryState } from '@shared/utils/queryState'
import { ProjectsView } from './ProjectsView'
import { buildProjectRows } from './utils'

export const ProjectsController = () => {
  const projects = useGetProjectsQuery()
  const [setSkipped, change] = useSetProjectSkippedMutation()

  // Relative times are measured from the moment the list last changed.
  const [now, setNow] = useState(Date.now)
  useEffect(() => setNow(Date.now()), [projects.data])

  const state = useMemo(
    () => toQueryState(projects.data && buildProjectRows(projects.data), [projects.error]),
    [projects.data, projects.error]
  )

  const handleToggle = (key: string, skipped: boolean) => {
    void setSkipped({ key, skipped })
  }

  return (
    <ProjectsView
      projects={state}
      now={now}
      toggleError={change.isError ? errorMessage(change.error) : undefined}
      onToggle={handleToggle}
    />
  )
}
