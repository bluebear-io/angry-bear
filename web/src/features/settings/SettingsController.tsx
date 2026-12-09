import { useEffect, useMemo, useState } from 'react'
import { useGetAgentsQuery, useGetSettingsQuery, useUpdateSettingsMutation } from '@api/apiLogic'
import { useGlobalFilters } from '@shared/hooks/useGlobalFilters'
import { errorMessage, toQueryState } from '@shared/utils/queryState'
import { SettingsView } from './SettingsView'
import {
  draftFromSettings,
  isDraftChanged,
  isDraftValid,
  levelHint,
  savedMessage,
  settingsFromDraft,
} from './utils'
import type { SettingsDraft } from './types'

const ALL_AGENTS = '*'

export const SettingsController = () => {
  const { queryArg, projectsInView } = useGlobalFilters()
  const selection = useMemo(() => ({ projects: queryArg.projects }), [queryArg.projects])
  const settings = useGetSettingsQuery(selection)
  const agents = useGetAgentsQuery()
  const [updateSettings, update] = useUpdateSettingsMutation()

  const [draft, setDraft] = useState<SettingsDraft | null>(null)

  const saved = settings.data?.settings
  const level = settings.data?.editableLevel ?? 'none'
  const projectName = level === 'project' ? projectsInView[0]?.name : undefined

  useEffect(() => {
    if (saved) setDraft(draftFromSettings(saved))
  }, [saved])

  const state = useMemo(
    () => toQueryState(saved && draft ? null : undefined, [settings.error]),
    [saved, draft, settings.error]
  )

  const agentOptions = useMemo(() => {
    const known = [ALL_AGENTS, ...(agents.data ?? []).map((health) => health.agent).sort()]
    const current = draft?.defaultAgent
    return current === undefined || known.includes(current) ? known : [...known, current]
  }, [agents.data, draft?.defaultAgent])

  const handleDraftChange = (patch: Partial<SettingsDraft>) => {
    update.reset()
    setDraft((current) => (current ? { ...current, ...patch } : current))
  }

  const handleSave = () => {
    if (!saved || !draft) return
    updateSettings({ projects: selection.projects, settings: settingsFromDraft(saved, draft) })
  }

  const canSave = Boolean(
    level !== 'none' && saved && draft && isDraftValid(draft) && isDraftChanged(draft, saved)
  )

  return (
    <SettingsView
      settings={state}
      draft={draft ?? { skillTtlMinutes: '', stateTtlHours: '', defaultAgent: ALL_AGENTS }}
      readOnly={level === 'none'}
      hint={levelHint(level, projectName, selection.projects.length)}
      savedMessage={savedMessage(level, projectName)}
      agentOptions={agentOptions}
      canSave={canSave}
      saving={update.isLoading}
      saved={update.isSuccess}
      saveError={update.isError ? errorMessage(update.error) : undefined}
      onDraftChange={handleDraftChange}
      onSave={handleSave}
    />
  )
}
