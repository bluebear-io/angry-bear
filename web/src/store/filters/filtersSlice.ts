import { createSlice } from '@reduxjs/toolkit'
import type { PayloadAction } from '@reduxjs/toolkit'
import type { TimeRange } from '@api/apiTypes'

// App-wide filters every screen follows. An empty list selects everything.
export type FiltersState = { projects: string[]; agents: string[]; range: TimeRange }

export const INITIAL_FILTERS: FiltersState = { projects: [], agents: [], range: '24h' }

export const filtersSlice = createSlice({
  name: 'filters',
  initialState: INITIAL_FILTERS,
  reducers: {
    setProjects: (state, action: PayloadAction<string[]>) => {
      state.projects = action.payload
    },
    setAgents: (state, action: PayloadAction<string[]>) => {
      state.agents = action.payload
    },
    setRange: (state, action: PayloadAction<TimeRange>) => {
      state.range = action.payload
    },
  },
})

export const { setProjects, setAgents, setRange } = filtersSlice.actions
export const filtersReducer = filtersSlice.reducer
