import type { FilterArg } from '@api/apiTypes'

// The server reads repeated `project=` and `agent=` params; fetchBaseQuery's
// `params` would join an array into one comma-separated value instead.
export const withFilter = (path: string, filter: Partial<FilterArg>): string => {
  const params = new URLSearchParams()
  for (const project of filter.projects ?? []) params.append('project', project)
  for (const agent of filter.agents ?? []) params.append('agent', agent)
  if (filter.range) params.append('range', filter.range)
  const query = params.toString()
  return query === '' ? path : `${path}?${query}`
}
