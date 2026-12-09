import { useMemo } from 'react'
import { useGetJudgeRunsQuery } from '@api/apiLogic'
import { useGlobalFilters } from '@shared/hooks/useGlobalFilters'
import { toQueryState } from '@shared/utils/queryState'
import { JudgeRunsView } from './JudgeRunsView'

export const JudgeRunsController = () => {
  const { queryArg, projectsInView } = useGlobalFilters()
  const runs = useGetJudgeRunsQuery(queryArg)

  const runsState = useMemo(() => toQueryState(runs.data, [runs.error]), [runs.data, runs.error])
  const projectNames = useMemo(
    () => Object.fromEntries(projectsInView.map((project) => [project.key, project.name])),
    [projectsInView]
  )

  return (
    <JudgeRunsView
      runs={runsState}
      showProject={projectsInView.length > 1}
      projectNames={projectNames}
    />
  )
}
