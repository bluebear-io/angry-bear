import { useCallback, useEffect, useMemo } from 'react'
import { useGetProjectsQuery } from '@api/apiLogic'
import { useAppDispatch, useAppSelector } from '@store/hooks'
import { setAgents, setProjects, setRange } from '@store/filters/filtersSlice'
import { selectFilters } from '@store/filters/selectors'
import type { DetectedProject, FilterArg, TimeRange } from '@api/apiTypes'
import type { FiltersState } from '@store/filters/filtersSlice'

export type GlobalFilters = {
  filters: FiltersState
  queryArg: FilterArg
  // The non-skipped projects whose data the selection shows; empty until projects load.
  projectsInView: DetectedProject[]
  setProjects: (keys: string[]) => void
  setAgents: (agents: string[]) => void
  setRange: (range: TimeRange) => void
}

export const useGlobalFilters = (): GlobalFilters => {
  const dispatch = useAppDispatch()
  const filters = useAppSelector(selectFilters)
  const projects = useGetProjectsQuery()

  const projectsInView = useMemo(
    () =>
      (projects.data ?? []).filter(
        (project) =>
          !project.skipped &&
          (filters.projects.length === 0 || filters.projects.includes(project.key))
      ),
    [projects.data, filters.projects]
  )

  // A saved selection can name a project the server no longer detects, or one
  // that has since been skipped and shows no data.
  useEffect(() => {
    if (!projects.data) return
    const known = new Set(
      projects.data.filter((project) => !project.skipped).map((project) => project.key)
    )
    const kept = filters.projects.filter((key) => known.has(key))
    if (kept.length !== filters.projects.length) dispatch(setProjects(kept))
  }, [projects.data, filters.projects, dispatch])

  const handleProjects = useCallback((keys: string[]) => dispatch(setProjects(keys)), [dispatch])
  const handleAgents = useCallback((agents: string[]) => dispatch(setAgents(agents)), [dispatch])
  const handleRange = useCallback((range: TimeRange) => dispatch(setRange(range)), [dispatch])

  return {
    filters,
    queryArg: filters,
    projectsInView,
    setProjects: handleProjects,
    setAgents: handleAgents,
    setRange: handleRange,
  }
}
