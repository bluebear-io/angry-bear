export const formatDuration = (seconds: number): string =>
  seconds < 60 ? `${seconds} s` : `${Math.floor(seconds / 60)} min ${seconds % 60} s`

export const formatStarted = (iso: string): string => new Date(iso).toLocaleString()
