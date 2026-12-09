import { useNavigate } from '@tanstack/react-router'
import { useMemo } from 'react'
import { useGetSkillsQuery } from '@api/apiLogic'
import { useGlobalFilters } from '@shared/hooks/useGlobalFilters'
import { toQueryState } from '@shared/utils/queryState'
import { SkillsView } from './SkillsView'
import { buildSkillRows } from './utils'
import type { SkillRow } from './types'

export const SkillsController = () => {
  const { queryArg } = useGlobalFilters()
  const skills = useGetSkillsQuery(queryArg)
  const navigate = useNavigate()

  const state = useMemo(
    () => toQueryState(skills.data && buildSkillRows(skills.data), [skills.error]),
    [skills.data, skills.error]
  )

  const handleOpen = (row: SkillRow) =>
    void navigate({
      to: '/skills/$name',
      params: { name: row.name },
      search: { project: row.project },
    })

  return <SkillsView rows={state} onOpen={handleOpen} />
}
