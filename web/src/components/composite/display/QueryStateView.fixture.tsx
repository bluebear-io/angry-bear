import { Text } from '@components/base/Text'
import { QueryStateView } from './QueryStateView'
import type { QueryState } from '@shared/utils/queryState'

const render = (state: QueryState<string[]>) => (
  <QueryStateView
    state={state}
    loadingMessage="Loading..."
    emptyMessage="Nothing here yet."
    isEmpty={(items) => items.length === 0}
  >
    {(items) => <Text>{items.join(', ')}</Text>}
  </QueryStateView>
)

export default {
  Loading: render({ kind: 'loading' }),
  Error: render({ kind: 'error', message: 'Request failed (500)' }),
  Empty: render({ kind: 'ready', data: [] }),
  Ready: render({ kind: 'ready', data: ['go', 'typescript'] }),
}
