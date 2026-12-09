import type { RootState } from '@store/hooks'
import type { FiltersState } from './filtersSlice'

export const selectFilters = (state: RootState): FiltersState => state.filters
