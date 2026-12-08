import { VerdictCardView } from './VerdictCardView'
import { REFUSED_VERDICT } from './sampleRun'

export default {
  Pending: <VerdictCardView verdict={undefined} />,
  Passed: <VerdictCardView verdict={{ verdict: 'pass', violations: [], seconds: 90 }} />,
  Refused: <VerdictCardView verdict={REFUSED_VERDICT} />,
  Error: (
    <VerdictCardView
      verdict={{
        verdict: 'error',
        violations: null,
        message: 'no readable verdict from the parent judge after 140 s',
      }}
    />
  ),
}
