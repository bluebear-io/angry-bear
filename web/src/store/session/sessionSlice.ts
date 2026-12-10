import { createSlice } from '@reduxjs/toolkit'
import type { PayloadAction } from '@reduxjs/toolkit'

export type SessionState = {
  token: string | null
}

const initialState: SessionState = { token: null }

const sessionSlice = createSlice({
  name: 'session',
  initialState,
  reducers: {
    setToken: (state, action: PayloadAction<string | null>) => {
      state.token = action.payload
    },
  },
})

export const { setToken } = sessionSlice.actions
export const sessionReducer = sessionSlice.reducer
