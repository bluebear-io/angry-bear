import type { RuleDestination } from '@api/apiTypes'

export const DESTINATION_CHOICES: { value: RuleDestination; label: string }[] = [
  { value: 'repo', label: 'repo (shared via git)' },
  { value: 'machine', label: 'this machine' },
]

export const DESTINATION_SHORT: Record<RuleDestination, string> = {
  repo: 'repo',
  machine: 'this machine',
}
