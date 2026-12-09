import type { TreeEntry } from '@api/apiTypes'
import type { CheckDraft } from './types'

export const patternOf = (entry: TreeEntry): string => (entry.dir ? `${entry.path}/**` : entry.path)

export const effectivePattern = (draft: CheckDraft): string =>
  draft.custom.trim() === '' ? draft.pattern : draft.custom

export const isCheckDraftValid = (draft: CheckDraft): boolean =>
  draft.skill !== '' && effectivePattern(draft).trim() !== ''

export const toggled = (values: string[], value: string): string[] =>
  values.includes(value) ? values.filter((candidate) => candidate !== value) : [...values, value]
