import { useNavigate } from '@tanstack/react-router'
import { useEffect, useMemo, useState } from 'react'
import { useGetProjectsQuery, useSetProjectSkippedMutation } from '@api/apiLogic'
import { errorMessage, toQueryState } from '@shared/utils/queryState'
import { ProjectsView } from './ProjectsView'
import { buildProjectRows } from './utils'

export const ProjectsController = () => {
  const projects = useGetProjectsQuery()
  const [setSkipped] = useSetProjectSkippedMutation()
  const navigate = useNavigate()
  // The value each in-flight toggle asked for. A stream refetch can return the
  // old value mid-request, so the page shows this until the request settles.
  const [pending, setPending] = useState<Record<string, boolean>>({})
  const [toggleError, setToggleError] = useState<string>()

  // Relative times are measured from the moment the list last changed.
  const [now, setNow] = useState(Date.now)
  useEffect(() => setNow(Date.now()), [projects.data])

  const state = useMemo(
    () =>
      toQueryState(
        projects.data &&
          buildProjectRows(projects.data).map((row) => ({
            ...row,
            skipped: pending[row.key] ?? row.skipped,
            pending: row.key in pending,
          })),
        [projects.error]
      ),
    [projects.data, projects.error, pending]
  )

  const handleToggle = async (key: string, skipped: boolean) => {
    setToggleError(undefined)
    setPending((current) => ({ ...current, [key]: skipped }))
    try {
      await setSkipped({ key, skipped }).unwrap()
    } catch (error) {
      setToggleError(errorMessage(error))
    } finally {
      setPending((current) =>
        Object.fromEntries(Object.entries(current).filter(([k]) => k !== key))
      )
    }
  }

  return (
    <ProjectsView
      projects={state}
      now={now}
      toggleError={toggleError}
      onToggle={(key, skipped) => void handleToggle(key, skipped)}
      onOpen={(key) => void navigate({ to: '/projects/$key', params: { key } })}
    />
  )
}
