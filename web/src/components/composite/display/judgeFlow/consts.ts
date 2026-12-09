// The tools whose path a bubble names, and the verb it says them with.
export const TOOL_VERBS: Record<string, string> = {
  Read: 'Reading',
  Grep: 'Searching',
  Glob: 'Listing',
}

export const PARENT_WHO = 'parent judge'

export const NO_DIFF_NOTE =
  "This run's diff was not kept: it was judged before the judge kept each checker's patch."
