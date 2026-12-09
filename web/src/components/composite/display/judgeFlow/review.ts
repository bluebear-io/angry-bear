import { SHORT_RULE_MAX } from './consts'
import { checkerTone, plural, severityTone } from './utils'
import type { CheckerReview, ReviewComment, ReviewFile } from '@api/apiTypes'
import type { CheckerState, Tone } from './types'

// A rule as one short line: whole up to SHORT_RULE_MAX characters, else cut
// at the last word boundary within it, with an ellipsis.
export const shortRule = (rule: string): string => {
  const text = rule.trim().replace(/\s+/g, ' ')
  if (text.length <= SHORT_RULE_MAX) return text
  const head = text.slice(0, SHORT_RULE_MAX + 1)
  const space = head.lastIndexOf(' ')
  return `${(space > 0 ? head.slice(0, space) : text.slice(0, SHORT_RULE_MAX)).trimEnd()}…`
}

export const violatesText = (file: ReviewFile): string =>
  `Violates: ${file.rules.map(shortRule).join(' · ')}`

export const commentTone = (comment: ReviewComment): Tone => {
  if (comment.dropped) return 'neutral'
  if (comment.blocks) return 'block'
  const tone = severityTone(comment.severity)
  return tone === 'neutral' || tone === 'block' ? 'warn' : tone
}

export const fileStatusTone = (status: ReviewFile['status']): Tone => {
  switch (status) {
    case 'fail':
      return 'block'
    case 'warn':
      return 'warn'
    case 'pass':
      return 'pass'
    default: {
      const exhaustive: never = status
      return exhaustive
    }
  }
}

export const fileStatusText = (status: ReviewFile['status']): string => {
  switch (status) {
    case 'fail':
      return 'failed'
    case 'warn':
      return 'warned'
    case 'pass':
      return 'passed'
    default: {
      const exhaustive: never = status
      return exhaustive
    }
  }
}

export const reviewCounts = (review: CheckerReview): string => {
  const count = (status: ReviewFile['status']) =>
    review.files.filter((file) => file.status === status).length
  const warned = count('warn')
  return [
    plural(review.files.length, 'file'),
    `${count('fail')} failed`,
    warned > 0 && `${warned} warned`,
    `${count('pass')} passed`,
  ]
    .filter(Boolean)
    .join(' · ')
}

export type CheckerStatusLook = { text: string; tone: Tone }

export const checkerStatus = (checker: CheckerState): CheckerStatusLook => {
  const tone = checkerTone(checker)
  switch (checker.status) {
    case 'waiting':
      return { text: 'Waiting', tone: 'neutral' }
    case 'running':
      return { text: 'Checking', tone: 'neutral' }
    case 'failed':
      return { text: 'Failed', tone: 'failed' }
    case 'done':
      switch (tone) {
        case 'block':
          return { text: 'Blocks', tone }
        case 'ask':
          return { text: 'Asks', tone }
        case 'warn':
          return { text: 'Warns', tone }
        default:
          return { text: 'Passed', tone: 'pass' }
      }
    default: {
      const exhaustive: never = checker.status
      return exhaustive
    }
  }
}
