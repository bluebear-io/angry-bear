import { useEffect, useMemo, useState } from 'react'
import {
  useGetHooksQuery,
  useGetProjectsQuery,
  useGetSettingsQuery,
  useSelectProjectMutation,
  useUpdateSettingsMutation,
} from '@api/apiLogic'
import { errorMessage, toQueryState } from '@shared/utils/queryState'
import { SettingsView } from './SettingsView'
import { draftFromSettings, isDraftChanged, isDraftValid, settingsFromDraft } from './utils'
import type { SettingsLevel } from '@api/apiTypes'
import type { SettingsDraft } from './types'

const ALL_AGENTS = '*'

export const SettingsController = () => {
  const settings = useGetSettingsQuery()
  const projects = useGetProjectsQuery()
  const hooks = useGetHooksQuery()
  const [updateSettings, update] = useUpdateSettingsMutation()
  const [selectProject, checkout] = useSelectProjectMutation()

  const [draft, setDraft] = useState<SettingsDraft | null>(null)
  const [level, setLevel] = useState<SettingsLevel>('project')

  useEffect(() => {
    if (settings.data) setDraft(draftFromSettings(settings.data))
  }, [settings.data])

  const state = useMemo(
    () => toQueryState(settings.data && draft ? null : undefined, [settings.error]),
    [settings.data, draft, settings.error]
  )

  const agentOptions = useMemo(() => {
    const known = [ALL_AGENTS, ...Object.keys(hooks.data ?? {}).sort()]
    const current = draft?.defaultAgent
    return current === undefined || known.includes(current) ? known : [...known, current]
  }, [hooks.data, draft?.defaultAgent])

  const handleDraftChange = (patch: Partial<SettingsDraft>) => {
    update.reset()
    setDraft((current) => (current ? { ...current, ...patch } : current))
  }

  const handleLevelChange = (next: SettingsLevel) => {
    update.reset()
    setLevel(next)
  }

  const handleCheckoutChange = (root: string) => selectProject({ root })

  const handleSave = () => {
    if (!settings.data || !draft) return
    updateSettings({ settings: settingsFromDraft(settings.data, draft), level })
  }

  const canSave = Boolean(
    settings.data && draft && isDraftValid(draft) && isDraftChanged(draft, settings.data)
  )

  return (
    <SettingsView
      settings={state}
      draft={draft ?? { skillTtlMinutes: '', stateTtlHours: '', defaultAgent: ALL_AGENTS }}
      level={level}
      projectRoot={projects.data?.current.root ?? ''}
      checkoutPaths={projects.data?.current.paths ?? []}
      agentOptions={agentOptions}
      canSave={canSave}
      saving={update.isLoading}
      saved={update.isSuccess}
      saveError={update.isError ? errorMessage(update.error) : undefined}
      checkoutError={checkout.isError ? errorMessage(checkout.error) : undefined}
      onLevelChange={handleLevelChange}
      onDraftChange={handleDraftChange}
      onCheckoutChange={handleCheckoutChange}
      onSave={handleSave}
    />
  )
}
