import { JUDGE_LIST_FIELDS, JUDGE_NUMBER_FIELDS, JUDGE_TEXT_FIELDS } from './consts'
import type { EditableLevel, Settings } from '@api/apiTypes'
import type { JudgeDraft, SettingsDraft } from './types'

type JudgeConfig = NonNullable<Settings['judge']>

const LIST_SEPARATOR = ', '

const splitList = (value: string): string[] =>
  value
    .split(',')
    .map((entry) => entry.trim())
    .filter(Boolean)

// The judge treats 0 as "use the default", as an absent value.
const numberText = (value: number | undefined): string =>
  value !== undefined && value > 0 ? String(value) : ''

export const judgeDraftFromConfig = (judge: JudgeConfig | undefined): JudgeDraft => ({
  enabled: judge?.enabled ?? false,
  requirePlan: judge?.requirePlan ?? false,
  checkerModel: judge?.checkerModel ?? '',
  checkerEffort: judge?.checkerEffort ?? '',
  parentModel: judge?.parentModel ?? '',
  parentEffort: judge?.parentEffort ?? '',
  maxCheckers: numberText(judge?.maxCheckers),
  maxUsd: numberText(judge?.maxUsd),
  concurrency: numberText(judge?.concurrency),
  timeoutMinutes: numberText(judge?.timeoutMinutes),
  maxDiffBytes: numberText(judge?.maxDiffBytes),
  mergeUnderLines: numberText(judge?.mergeUnderLines),
  claudeBin: judge?.claudeBin ?? '',
  stateDir: judge?.stateDir ?? '',
  skillDirs: (judge?.skillDirs ?? []).join(LIST_SEPARATOR),
  ignoreSkills: (judge?.ignoreSkills ?? []).join(LIST_SEPARATOR),
  planPaths: (judge?.planPaths ?? []).join(LIST_SEPARATOR),
  planSkills: (judge?.planSkills ?? []).join(LIST_SEPARATOR),
})

export const draftFromSettings = (settings: Settings): SettingsDraft => ({
  skillTtlMinutes: String(settings.skillTtlMinutes),
  stateTtlHours: String(settings.stateTtlHours),
  defaultAgent: settings.defaultAgent,
  judge: judgeDraftFromConfig(settings.judge),
})

export const isWholeNumber = (value: string): boolean => /^\d+$/.test(value.trim())

const isAmount = (value: string): boolean => /^\d+(\.\d+)?$/.test(value.trim())

export const isJudgeNumberValid = (field: keyof JudgeDraft, value: string): boolean =>
  value.trim() === '' || (field === 'maxUsd' ? isAmount(value) : isWholeNumber(value))

export const isDraftValid = (draft: SettingsDraft): boolean =>
  isWholeNumber(draft.skillTtlMinutes) &&
  isWholeNumber(draft.stateTtlHours) &&
  JUDGE_NUMBER_FIELDS.every(({ field }) => isJudgeNumberValid(field, draft.judge[field]))

// A boolean the config never set stays unset while it is false, so saving
// does not write a value equal to the default.
const setFlag = (judge: JudgeConfig, key: 'enabled' | 'requirePlan', value: boolean) => {
  if (value) judge[key] = true
  else if (judge[key] !== undefined) judge[key] = false
}

const setString = (
  judge: JudgeConfig,
  key: 'checkerModel' | 'checkerEffort' | 'parentModel' | 'parentEffort' | 'claudeBin' | 'stateDir',
  value: string
) => {
  const trimmed = value.trim()
  if (trimmed) judge[key] = trimmed
  else delete judge[key]
}

// Keeps the judge keys the form does not edit (skill map, severity policy).
export const judgeFromDraft = (
  judge: JudgeConfig | undefined,
  draft: JudgeDraft
): JudgeConfig | undefined => {
  const next: JudgeConfig = { ...judge }
  setFlag(next, 'enabled', draft.enabled)
  setFlag(next, 'requirePlan', draft.requirePlan)
  setString(next, 'checkerModel', draft.checkerModel)
  setString(next, 'checkerEffort', draft.checkerEffort)
  setString(next, 'parentModel', draft.parentModel)
  setString(next, 'parentEffort', draft.parentEffort)
  for (const { field } of JUDGE_TEXT_FIELDS) setString(next, field, draft[field])
  for (const { field } of JUDGE_NUMBER_FIELDS) {
    const value = draft[field].trim()
    if (value) next[field] = Number(value)
    else delete next[field]
  }
  for (const { field } of JUDGE_LIST_FIELDS) {
    const entries = splitList(draft[field])
    if (entries.length > 0) next[field] = entries
    else delete next[field]
  }
  return judge === undefined && Object.keys(next).length === 0 ? undefined : next
}

const normalizedJudge = (draft: JudgeDraft): JudgeDraft =>
  judgeDraftFromConfig(judgeFromDraft(undefined, draft))

export const isDraftChanged = (draft: SettingsDraft, settings: Settings): boolean => {
  const saved = draftFromSettings(settings)
  return (
    saved.skillTtlMinutes !== draft.skillTtlMinutes.trim() ||
    saved.stateTtlHours !== draft.stateTtlHours.trim() ||
    saved.defaultAgent !== draft.defaultAgent ||
    JSON.stringify(saved.judge) !== JSON.stringify(normalizedJudge(draft.judge))
  )
}

export const settingsFromDraft = (settings: Settings, draft: SettingsDraft): Settings => {
  const judge = judgeFromDraft(settings.judge, draft.judge)
  return {
    ...settings,
    skillTtlMinutes: Number(draft.skillTtlMinutes),
    stateTtlHours: Number(draft.stateTtlHours),
    defaultAgent: draft.defaultAgent,
    ...(judge === undefined ? {} : { judge }),
  }
}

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
