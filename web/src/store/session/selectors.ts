import type { RootState } from '@store/hooks'

export const selectToken = (state: RootState): string | null => state.session.token
