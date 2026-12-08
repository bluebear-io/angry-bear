import { configureStore } from '@reduxjs/toolkit'
import { apiLogic } from '@api/apiLogic'
import { sessionReducer } from '@store/session/sessionSlice'

// apiLogic is apiBase with its tag types: the state type must carry them for selectors.
export const makeStore = () =>
  configureStore({
    reducer: {
      [apiLogic.reducerPath]: apiLogic.reducer,
      session: sessionReducer,
    },
    middleware: (getDefault) => getDefault().concat(apiLogic.middleware),
  })

export const store = makeStore()
