import { fetchBaseQuery } from '@reduxjs/toolkit/query/react'
import type { BaseQueryFn, FetchArgs, FetchBaseQueryError } from '@reduxjs/toolkit/query/react'
import { selectToken } from '@store/session/selectors'
import { camelizeKeys } from '@api/utils/keys'
import type { RootState } from '@store/hooks'

// Per-endpoint knobs read by the base query. `rawKeys` exempts dictionary
// fields (keyed by ids or names, not field names) from camelization.
export type ApiExtraOptions = {
  rawKeys?: readonly string[]
}

const rawBaseQuery = fetchBaseQuery({
  baseUrl: '/api',
  prepareHeaders: (headers, { getState }) => {
    const token = selectToken(getState() as RootState)
    if (token) headers.set('X-Angry-Bear-Token', token)
    return headers
  },
})

export const baseQuery: BaseQueryFn<
  string | FetchArgs,
  unknown,
  FetchBaseQueryError,
  ApiExtraOptions
> = async (args, api, extraOptions) => {
  const result = await rawBaseQuery(args, api, extraOptions)
  if (result.data === undefined) return result
  return { ...result, data: camelizeKeys(result.data, extraOptions?.rawKeys) }
}
