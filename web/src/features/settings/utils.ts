import type { EditableLevel, Settings } from '@api/apiTypes'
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

// selectedCount tells the two read-only cases apart: several projects, or one
// project whose settings have no file of their own (it has no git remote).
export const levelHint = (
  level: EditableLevel,
  projectName: string | undefined,
  selectedCount: number
): string => {
  switch (level) {
    case 'global':
      return 'These are the machine defaults. Every project uses them unless it overrides a value.'
    case 'project':
      return `These values override the machine defaults for ${projectName ?? 'this project'} only.`
    case 'none':
      return selectedCount === 1
        ? 'This project has no git remote, so it has no settings of its own. Clear the project filter to edit the machine defaults.'
        : 'Pick one project to edit its settings, or clear the project filter to edit the machine defaults.'
    default: {
      const exhaustive: never = level
      return exhaustive
    }
  }
}

export const savedMessage = (level: EditableLevel, projectName: string | undefined): string =>
  level === 'project'
    ? `Saved the settings of ${projectName ?? 'this project'}.`
    : 'Saved the machine defaults.'
