import { useMemo } from 'react'
import { useGetProjectsQuery, useGetSkillContentQuery } from '@api/apiLogic'
import { skipToken } from '@reduxjs/toolkit/query'
import { toQueryState } from '@shared/utils/queryState'
import { SkillDetailView } from './SkillDetailView'
import { GLOBAL_PROJECT } from '../consts'
import type { QueryState } from '@shared/utils/queryState'
import type { SkillPage } from '../types'

export type SkillDetailControllerProps = {
  name: string
  // The project the Skills page linked from; the skill file is read there.
  project: string | undefined
}

export const SkillDetailController = ({ name, project }: SkillDetailControllerProps) => {
  const content = useGetSkillContentQuery(project === undefined ? skipToken : { name, project })
  const projects = useGetProjectsQuery()

  const page = useMemo((): QueryState<SkillPage | null> => {
    if (project === undefined) return { kind: 'ready', data: null }
    const data = content.data
    if (!data) return toQueryState<SkillPage | null>(undefined, [content.error])
    const projectName = projects.data?.find((candidate) => candidate.key === project)?.name
    return {
      kind: 'ready',
      data: {
        name: data.name,
        description: data.description,
        project,
        projectLabel: data.project === GLOBAL_PROJECT ? GLOBAL_PROJECT : (projectName ?? project),
        markdown: data.markdown,
      },
    }
  }, [project, content.data, content.error, projects.data])

  return <SkillDetailView name={name} page={page} />
}
