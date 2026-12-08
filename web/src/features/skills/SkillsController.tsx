import { useMemo } from 'react'
import { useGetProjectsQuery, useGetRulesQuery, useGetSkillsQuery } from '@api/apiLogic'
import { toQueryState } from '@shared/utils/queryState'
import { SkillsView } from './SkillsView'
import { buildSkillRows } from './utils'

export const SkillsController = () => {
  const skills = useGetSkillsQuery()
  const rules = useGetRulesQuery()
  const projects = useGetProjectsQuery()

  const state = useMemo(() => {
    const rows =
      skills.data && rules.data && projects.data
        ? buildSkillRows(skills.data, rules.data, projects.data.current.root)
        : undefined
    return toQueryState(rows, [skills.error, rules.error, projects.error])
  }, [skills.data, rules.data, projects.data, skills.error, rules.error, projects.error])

  return <SkillsView skills={state} />
}
