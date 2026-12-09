import { useEffect, useMemo, useState } from 'react'
import { useGetAgentsQuery, useGetSettingsQuery, useUpdateSettingsMutation } from '@api/apiLogic'
import { useGlobalFilters } from '@shared/hooks/useGlobalFilters'
import { errorMessage, toQueryState } from '@shared/utils/queryState'
import { SettingsView } from './SettingsView'
import {
  draftFromSettings,
  isDraftChanged,
  isDraftValid,
  judgeDraftFromConfig,
  levelHint,
  savedMessage,
  settingsFromDraft,
} from './utils'
import type { JudgeDraft, SettingsDraft } from './types'

const ALL_AGENTS = '*'

export const SettingsController = () => {
  const { queryArg, projectsInView } = useGlobalFilters()
  const selection = useMemo(() => ({ projects: queryArg.projects }), [queryArg.projects])
  const settings = useGetSettingsQuery(selection)
  const agents = useGetAgentsQuery()
  const [updateSettings, update] = useUpdateSettingsMutation()

  // Keyed by selection: a draft edited for one selection is never shown or saved for another.
  const [draftState, setDraftState] = useState<{ key: string; draft: SettingsDraft } | null>(null)

  const selectionKey = JSON.stringify(selection.projects)
  // currentData, not data: data keeps the previous selection's settings while
  // the new one loads or after its request fails.
  const saved = settings.currentData?.settings
  const level = settings.currentData?.editableLevel ?? 'none'
  const judgeChoices = useMemo(
    () => ({
      models: settings.currentData?.judgeModels ?? [],
      efforts: settings.currentData?.judgeEfforts ?? [],
      defaults: settings.currentData?.judgeDefaults ?? {
        checkerModel: '',
        parentModel: '',
        effort: '',
      },
    }),
    [settings.currentData]
  )
  const projectName = level === 'project' ? projectsInView[0]?.name : undefined
  const draft = draftState?.key === selectionKey ? draftState.draft : null
  // A save's outcome belongs to the selection it saved; another selection does not show it.
  const updateShown = JSON.stringify(update.originalArgs?.projects) === selectionKey

  useEffect(() => {
    if (saved) setDraftState({ key: selectionKey, draft: draftFromSettings(saved) })
  }, [saved, selectionKey])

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
    setDraftState((current) =>
      current && current.key === selectionKey
        ? { key: current.key, draft: { ...current.draft, ...patch } }
        : current
    )
  }

  const handleJudgeChange = (patch: Partial<JudgeDraft>) => {
    if (draft) handleDraftChange({ judge: { ...draft.judge, ...patch } })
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
      draft={
        draft ?? {
          skillTtlMinutes: '',
          stateTtlHours: '',
          defaultAgent: ALL_AGENTS,
          judge: judgeDraftFromConfig(undefined),
        }
      }
      readOnly={level === 'none'}
      hint={levelHint(level, projectName, selection.projects.length)}
      savedMessage={savedMessage(level, projectName)}
      agentOptions={agentOptions}
      judgeChoices={judgeChoices}
      canSave={canSave}
      saving={update.isLoading}
      saved={updateShown && update.isSuccess}
      saveError={updateShown && update.isError ? errorMessage(update.error) : undefined}
      onDraftChange={handleDraftChange}
      onJudgeChange={handleJudgeChange}
      onSave={handleSave}
    />
  )
}
