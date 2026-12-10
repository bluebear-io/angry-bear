import { logger } from '@shared/utils/logger'
import type { FiltersState } from './filtersSlice'

const STORAGE_KEY = 'angry-bear.filters'

const isStringList = (value: unknown): value is string[] =>
  Array.isArray(value) && value.every((item) => typeof item === 'string')

const isValidState = (value: unknown): value is FiltersState => {
  if (typeof value !== 'object' || value === null) return false
  const candidate = value as Record<string, unknown>
  return (
    isStringList(candidate.projects) &&
    isStringList(candidate.agents) &&
    (candidate.range === '24h' || candidate.range === '7d')
  )
}

export const readStoredFilters = (): FiltersState | null => {
  try {
    const raw = sessionStorage.getItem(STORAGE_KEY)
    if (!raw) return null
    const parsed: unknown = JSON.parse(raw)
    if (isValidState(parsed)) return parsed
    logger.warn('Ignoring invalid filters in sessionStorage', parsed)
    return null
  } catch (error) {
    logger.error('Failed to read filters from sessionStorage', error)
    return null
  }
}

export const writeStoredFilters = (state: FiltersState): void => {
  try {
    sessionStorage.setItem(STORAGE_KEY, JSON.stringify(state))
  } catch (error) {
    logger.error('Failed to persist filters to sessionStorage', error)
  }
}
