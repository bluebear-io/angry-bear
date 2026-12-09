import { TOOL_VERBS } from './consts'
import type { JudgeModel, RunSummary } from '@api/apiTypes'
import type { CheckerState, Finding, FlowStatus, RunOutcome, Tone } from './types'

export const runOutcome = (summary: RunSummary): RunOutcome => {
  switch (summary.status) {
    case 'running':
      return 'running'
    case 'pass':
      return summary.warnings > 0 ? 'warned' : 'passed'
    case 'fail':
      return summary.refused ? 'refused' : 'warned'
    case 'error':
      return 'error'
    case 'overridden':
      return 'overridden'
    default: {
      const exhaustive: never = summary.status
      return exhaustive
    }
  }
}

export const modelName = (models: JudgeModel[], id: string | undefined): string | undefined =>
  models.find((model) => model.id === id)?.name ?? id

// Runs recorded before the judge kept its efforts name only the model.
export const sessionLabel = (
  model: string | undefined,
  effort: string | undefined
): string | undefined => (model && effort ? `${model} · ${effort}` : model)

export const plural = (count: number, one: string, many = `${one}s`): string =>
  `${count} ${count === 1 ? one : many}`

export const location = (file: string, line: number | undefined): string =>
  line ? `${file}:${line}` : file

// The model picks a finding's severity, so an unknown one is plain talk.
export const severityTone = (severity: string | undefined): Tone => {
  switch (severity) {
    case 'block':
    case 'ask':
    case 'warn':
      return severity
    default:
      return 'neutral'
  }
}

const TONE_RANK: Tone[] = ['block', 'ask', 'warn']

// A checker's findings the parent judge kept, or all of them before its verdict.
export const keptFindings = (checker: CheckerState): Finding[] =>
  checker.findings.filter((finding) => !finding.dropped)

// A checker's worst finding, or pass once it is done with none.
export const checkerTone = (checker: CheckerState): Tone => {
  if (checker.status === 'failed') return 'failed'
  const tones = keptFindings(checker).map((finding) => severityTone(finding.severity))
  const worst = TONE_RANK.find((tone) => tones.includes(tone))
  if (worst) return worst
  return checker.status === 'done' ? 'pass' : 'neutral'
}

export const fileTone = (checker: CheckerState, file: string): Tone => {
  const tones = keptFindings(checker)
    .filter((finding) => finding.file === file)
    .map((finding) => severityTone(finding.severity))
  return TONE_RANK.find((tone) => tones.includes(tone)) ?? 'neutral'
}

// A path the session read, relative to the checkout; undefined for a file
// outside it, such as the judge's own patch of the change.
export const repoPath = (top: string, path: string): string | undefined => {
  if (!path.startsWith('/')) return path
  const prefix = top.endsWith('/') ? top : `${top}/`
  return path.startsWith(prefix) ? path.slice(prefix.length) : undefined
}

// The repository path a model meant: relative to top, without "./", and
// without a diff's "a/" or "b/" unless that names a real directory of a known
// path. The server's review normalizes the same way.
export const normalizePath = (top: string, path: string, known: string[]): string => {
  let normalized = path.trim()
  if (normalized.startsWith('/')) normalized = repoPath(top, normalized) ?? normalized
  while (normalized.startsWith('./')) normalized = normalized.slice(2)
  if (known.includes(normalized)) return normalized
  for (const prefix of ['a/', 'b/']) {
    const rest = normalized.slice(prefix.length)
    if (normalized.startsWith(prefix) && known.includes(rest)) return rest
  }
  return normalized
}

export const toolText = (tool: string, path: string): string =>
  `${TOOL_VERBS[tool] ?? tool} ${path}`

// m:ss from the run's start.
export const clock = (started: string, at: string): string => {
  const seconds = Math.max(0, Math.floor((Date.parse(at) - Date.parse(started)) / 1000))
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`
}

export const money = (usd: number): string => `$${usd.toFixed(2)}`

export const bubbleToneClass = (tone: Tone): string => {
  switch (tone) {
    case 'block':
    case 'failed':
      return 'bg-severity-critical-soft'
    case 'ask':
      return 'bg-severity-high-soft'
    case 'warn':
      return 'bg-severity-medium-soft'
    case 'pass':
      return 'bg-success-soft'
    case 'neutral':
      return 'bg-bubble'
    default: {
      const exhaustive: never = tone
      return exhaustive
    }
  }
}

export const toneTextClass = (tone: Tone): string => {
  switch (tone) {
    case 'block':
    case 'failed':
      return 'text-severity-critical'
    case 'ask':
      return 'text-severity-high'
    case 'warn':
      return 'text-severity-medium'
    case 'pass':
      return 'text-success'
    case 'neutral':
      return 'text-muted-foreground'
    default: {
      const exhaustive: never = tone
      return exhaustive
    }
  }
}

export const toneDotClass = (tone: Tone): string => {
  switch (tone) {
    case 'block':
    case 'failed':
      return 'bg-severity-critical'
    case 'ask':
      return 'bg-severity-high'
    case 'warn':
      return 'bg-severity-medium'
    case 'pass':
      return 'bg-success'
    case 'neutral':
      return 'bg-flow-active'
    default: {
      const exhaustive: never = tone
      return exhaustive
    }
  }
}

// A verdict tag: light text on the deep step of the severity's hue.
export const tagToneClass = (tone: Tone): string => {
  switch (tone) {
    case 'block':
    case 'failed':
      return 'bg-severity-critical-deep text-severity-critical-soft'
    case 'ask':
      return 'bg-severity-high-deep text-severity-high-soft'
    case 'warn':
      return 'bg-severity-medium-deep text-severity-medium-soft'
    case 'pass':
    case 'neutral':
      return 'bg-muted text-muted-foreground'
    default: {
      const exhaustive: never = tone
      return exhaustive
    }
  }
}

export const nodeBorderClass = (status: FlowStatus, tone: Tone): string => {
  switch (status) {
    case 'waiting':
      return 'border-border-strong'
    case 'running':
      return 'border-flow-active'
    case 'failed':
      return 'border-severity-critical'
    case 'done':
      return tone === 'neutral' ? 'border-success' : toneBorderClass(tone)
    default: {
      const exhaustive: never = status
      return exhaustive
    }
  }
}

export const toneBorderClass = (tone: Tone): string => {
  switch (tone) {
    case 'block':
    case 'failed':
      return 'border-severity-critical'
    case 'ask':
      return 'border-severity-high'
    case 'warn':
      return 'border-severity-medium'
    case 'pass':
    case 'neutral':
      return 'border-success'
    default: {
      const exhaustive: never = tone
      return exhaustive
    }
  }
}
