// The tools whose path a bubble names, and the verb it says them with.
export const TOOL_VERBS: Record<string, string> = {
  Read: 'Reading',
  Grep: 'Searching',
  Glob: 'Listing',
}

export const PARENT_WHO = 'parent judge'

export const ROOT_ONLY_NOTE = 'root judge only: no files are mapped to skills'

export const NO_DIFF_NOTE =
  "This run's diff was not kept: it was judged before the judge kept each checker's patch."

export const DROPPED_LABEL = 'dropped by the parent judge'

// A short rule name keeps at most this many characters before its ellipsis.
export const SHORT_RULE_MAX = 60
