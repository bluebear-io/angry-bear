import { VerdictCardView } from './VerdictCardView'
import {
  ERROR_MESSAGE,
  ERROR_SUMMARY,
  REFUSED_SUMMARY,
  REFUSED_VERDICT,
  RUNNING_SUMMARY,
} from './sampleRun'

const warningOnly = {
  ...REFUSED_VERDICT,
  violations: (REFUSED_VERDICT.violations ?? []).map((violation) => ({
    ...violation,
    severity: 'warn',
  })),
}

export default {
  Pending: <VerdictCardView verdict={undefined} summary={RUNNING_SUMMARY} />,
  Passed: (
    <VerdictCardView
      verdict={{ verdict: 'pass', violations: [], seconds: 90 }}
      summary={{ ...REFUSED_SUMMARY, status: 'pass', refused: false, blocking: 0 }}
    />
  ),
  PassedWithWarnings: (
    <VerdictCardView
      verdict={warningOnly}
      summary={{ ...REFUSED_SUMMARY, refused: false, blocking: 0, warnings: 2 }}
    />
  ),
  Refused: <VerdictCardView verdict={REFUSED_VERDICT} summary={REFUSED_SUMMARY} />,
  Error: (
    <VerdictCardView
      verdict={{ verdict: 'error', violations: null, message: ERROR_MESSAGE }}
      summary={ERROR_SUMMARY}
    />
  ),
}
