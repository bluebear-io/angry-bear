export const formatStarted = (iso: string): string => new Date(iso).toLocaleString()

// Event times show local date and time: the log records them in UTC, and a
// range longer than a day spans several dates.
export const formatEventTime = (iso: string): string =>
  new Date(iso).toLocaleString(undefined, {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
