import type { Settings } from '@api/apiTypes'
import type { SettingsDraft } from './types'

export const draftFromSettings = (settings: Settings): SettingsDraft => ({
  skillTtlMinutes: String(settings.skillTtlMinutes),
  stateTtlHours: String(settings.stateTtlHours),
  defaultAgent: settings.defaultAgent,
})

const isWholeNumber = (value: string): boolean => /^\d+$/.test(value.trim())

export const isDraftValid = (draft: SettingsDraft): boolean =>
  isWholeNumber(draft.skillTtlMinutes) && isWholeNumber(draft.stateTtlHours)

export const isDraftChanged = (draft: SettingsDraft, settings: Settings): boolean => {
  const saved = draftFromSettings(settings)
  return (
    saved.skillTtlMinutes !== draft.skillTtlMinutes.trim() ||
    saved.stateTtlHours !== draft.stateTtlHours.trim() ||
    saved.defaultAgent !== draft.defaultAgent
  )
}

export const settingsFromDraft = (settings: Settings, draft: SettingsDraft): Settings => ({
  ...settings,
  skillTtlMinutes: Number(draft.skillTtlMinutes),
  stateTtlHours: Number(draft.stateTtlHours),
  defaultAgent: draft.defaultAgent,
})
