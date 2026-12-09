import { configureStore } from '@reduxjs/toolkit'
import { apiLogic } from '@api/apiLogic'
import { filtersReducer, INITIAL_FILTERS } from '@store/filters/filtersSlice'
import { readStoredFilters, writeStoredFilters } from '@store/filters/filtersStorage'
import { sessionReducer } from '@store/session/sessionSlice'

// apiLogic is apiBase with its tag types: the state type must carry them for selectors.
export const makeStore = () => {
  const store = configureStore({
    reducer: {
      [apiLogic.reducerPath]: apiLogic.reducer,
      session: sessionReducer,
      filters: filtersReducer,
    },
    preloadedState: { filters: readStoredFilters() ?? INITIAL_FILTERS },
    middleware: (getDefault) => getDefault().concat(apiLogic.middleware),
  })
  let saved = store.getState().filters
  store.subscribe(() => {
    const { filters } = store.getState()
    if (filters === saved) return
    saved = filters
    writeStoredFilters(filters)
  })
  return store
}

export const store = makeStore()
