import type { Check, RuleDestination } from '@api/apiTypes'

export type ProjectSummary = {
  key: string
  name: string
  skipped: boolean
  // A skip change for this project is in flight.
  pending: boolean
}

// pattern is what the picker chose (or the edited check's pattern); a
// non-empty custom pattern wins over it.
export type CheckDraft = {
  skill: string
  destination: RuleDestination
  pattern: string
  custom: string
  // The check being edited.
  replace?: Check
}

// open: the folders shown expanded in the file picker.
export type EditorState =
  | { mode: 'closed' }
  | { mode: 'check'; draft: CheckDraft; open: string[] }
  | { mode: 'context'; picked: string[]; open: string[] }

// one: a single file or folder (a folder means every file in it).
// files: any number of files.
export type PickMode = 'one' | 'files'

export type CheckRef = { skill: string } & Check
