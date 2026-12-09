import {
  ERROR_SUMMARY,
  OVERRIDDEN_SUMMARY,
  PASSED_SUMMARY,
  REFUSED_SUMMARY,
  REFUSED_VERDICT,
  RUNNING_SUMMARY,
  WARNING_ONLY_SUMMARY,
} from './sampleRun'
import { VerdictCardView } from './VerdictCardView'

const WARNING_VERDICT = {
  ...REFUSED_VERDICT,
  violations: (REFUSED_VERDICT.violations ?? []).slice(2),
}

export default {
  Waiting: <VerdictCardView verdict={undefined} summary={RUNNING_SUMMARY} />,
  Refused: <VerdictCardView verdict={REFUSED_VERDICT} summary={REFUSED_SUMMARY} />,
  Warned: <VerdictCardView verdict={WARNING_VERDICT} summary={WARNING_ONLY_SUMMARY} />,
  Passed: (
    <VerdictCardView verdict={{ verdict: 'pass', violations: [] }} summary={PASSED_SUMMARY} />
  ),
  Overridden: <VerdictCardView verdict={undefined} summary={OVERRIDDEN_SUMMARY} />,
  Error: (
    <VerdictCardView
      verdict={{ verdict: 'error', violations: null, message: ERROR_SUMMARY.message }}
      summary={ERROR_SUMMARY}
    />
  ),
}
