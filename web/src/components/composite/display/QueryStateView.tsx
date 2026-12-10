import type { ReactNode } from 'react'
import { StateMessageView } from '@components/composite/display/StateMessageView'
import type { QueryState } from '@shared/utils/queryState'

export type QueryStateViewProps<T> = {
  state: QueryState<T>
  loadingMessage: string
  emptyMessage: string
  isEmpty: (data: T) => boolean
  children: (data: T) => ReactNode
}

// Every data screen goes through here, so loading, empty and error are never forgotten.
export const QueryStateView = <T,>({
  state,
  loadingMessage,
  emptyMessage,
  isEmpty,
  children,
}: QueryStateViewProps<T>) => {
  switch (state.kind) {
    case 'loading':
      return <StateMessageView kind="loading" message={loadingMessage} />
    case 'error':
      return <StateMessageView kind="error" message={state.message} />
    case 'ready':
      return isEmpty(state.data) ? (
        <StateMessageView kind="empty" message={emptyMessage} />
      ) : (
        children(state.data)
      )
    default: {
      const exhaustive: never = state
      return exhaustive
    }
  }
}
