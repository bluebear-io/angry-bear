export type QueryState<T> =
  | { kind: 'loading' }
  | { kind: 'error'; message: string }
  | { kind: 'ready'; data: T }

type ErrorLike = { status?: unknown; data?: unknown; message?: unknown }

export const errorMessage = (error: unknown): string => {
  if (typeof error !== 'object' || error === null) return 'Unknown error'
  const { status, data, message } = error as ErrorLike
  if (typeof data === 'object' && data !== null && 'error' in data) {
    const serverMessage = (data as { error: unknown }).error
    if (typeof serverMessage === 'string') return serverMessage
  }
  if (typeof message === 'string') return message
  if (status !== undefined) return `Request failed (${String(status)})`
  return 'Unknown error'
}

// Data wins over an error: a failed refetch keeps showing the last good data.
export const toQueryState = <T>(data: T | undefined, errors: unknown[]): QueryState<T> => {
  if (data !== undefined) return { kind: 'ready', data }
  const failed = errors.find((error) => error !== undefined)
  if (failed !== undefined) return { kind: 'error', message: errorMessage(failed) }
  return { kind: 'loading' }
}
