import { ConnectorView } from './ConnectorView'
import type { FlowStatus } from './types'

const STATUSES: FlowStatus[] = ['waiting', 'running', 'done', 'failed']

export default {
  Statuses: (
    <div className="flex gap-8">
      {STATUSES.map((status) => (
        <ConnectorView key={status} status={status} />
      ))}
    </div>
  ),
}
