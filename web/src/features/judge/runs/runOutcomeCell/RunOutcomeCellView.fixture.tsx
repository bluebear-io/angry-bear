import { RunOutcomeCellView } from './RunOutcomeCellView'
import type { RunOutcome } from '../types'

const refused: RunOutcome = { verdict: 'fail', checkerCost: 0.35, durationSeconds: 141 }
const running: RunOutcome = { verdict: null, checkerCost: 0.12, durationSeconds: null }

export default {
  Refused: (
    <div className="flex gap-6">
      <RunOutcomeCellView stat="verdict" outcome={refused} failed={false} />
      <RunOutcomeCellView stat="cost" outcome={refused} failed={false} />
      <RunOutcomeCellView stat="duration" outcome={refused} failed={false} />
    </div>
  ),
  Running: (
    <div className="flex gap-6">
      <RunOutcomeCellView stat="verdict" outcome={running} failed={false} />
      <RunOutcomeCellView stat="duration" outcome={running} failed={false} />
    </div>
  ),
  Verdicts: (
    <div className="flex gap-6">
      <RunOutcomeCellView stat="verdict" outcome={{ ...refused, verdict: 'pass' }} failed={false} />
      <RunOutcomeCellView
        stat="verdict"
        outcome={{ ...refused, verdict: 'error' }}
        failed={false}
      />
    </div>
  ),
  Loading: <RunOutcomeCellView stat="verdict" outcome={undefined} failed={false} />,
  Unreadable: <RunOutcomeCellView stat="verdict" outcome={undefined} failed />,
}
