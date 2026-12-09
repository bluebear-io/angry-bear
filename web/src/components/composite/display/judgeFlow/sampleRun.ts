import type { RunEvent, RunMeta, RunSummary } from '@api/apiTypes'

export const ERRORS_CHECKER = 'go-coding-standards: errors'
export const TESTS_CHECKER = 'go-coding-standards: tests'
export const VIEWS_CHECKER = 'frontend-coding-standards'

const file = (path: string, skill: string) => ({ path, skills: [skill] })

const aspect = (skill: string, name: string) => ({ skill, name, text: '' })

export const SAMPLE_RUN_META: RunMeta = {
  id: '20261208T100000Z-a1b2c3',
  top: '/Users/dev/work/angry-bear',
  branch: 'feat/console-v2',
  session: 'session-1',
  started: '2026-12-08T10:00:00Z',
  checkers: [
    {
      skill: 'go-coding-standards',
      aspect: aspect('go-coding-standards', ERRORS_CHECKER),
      files: [
        file('internal/judge/job.go', 'go-coding-standards'),
        file('internal/judge/runs.go', 'go-coding-standards'),
      ],
    },
    {
      skill: 'go-coding-standards',
      aspect: aspect('go-coding-standards', TESTS_CHECKER),
      files: [file('internal/judge/job_test.go', 'go-coding-standards')],
    },
    {
      skill: 'frontend-coding-standards',
      aspect: aspect('frontend-coding-standards', VIEWS_CHECKER),
      files: [
        file('web/src/features/judge/flow/JudgeFlowView.tsx', 'frontend-coding-standards'),
        file('web/src/features/judge/runs/JudgeRunsView.tsx', 'frontend-coding-standards'),
        file('web/src/app/index.css', 'frontend-coding-standards'),
      ],
    },
  ],
}

const at = (second: number) =>
  `2026-12-08T10:${String(Math.floor(second / 60)).padStart(2, '0')}:${String(second % 60).padStart(2, '0')}Z`

export const WRITE_ERROR_SUMMARY = 'the error from os.WriteFile is dropped'

export const REFUSED_VERDICT: NonNullable<RunEvent['verdict']> = {
  verdict: 'fail',
  violations: [
    {
      file: 'internal/judge/job.go',
      line: 88,
      skill: 'go-coding-standards',
      rule: 'Handle every error',
      why: 'A failed verdict write is ignored, so the hook later reads no verdict.',
      evidence: '_ = os.WriteFile(j.VerdictFile, data, 0o644)',
      severity: 'block',
    },
    {
      file: 'web/src/features/judge/flow/JudgeFlowView.tsx',
      line: 30,
      skill: 'frontend-coding-standards',
      rule: 'Views are presentational',
      why: 'The view calls an RTK Query hook instead of receiving the run as a prop.',
      severity: 'ask',
      question: 'Keep the fetch in the view, or move it to the controller?',
    },
  ],
  seconds: 140,
}

// A refused run, in the order the judge recorded it.
export const SAMPLE_RUN_EVENTS: RunEvent[] = [
  { type: 'checker_started', at: at(1), checker: ERRORS_CHECKER, checkerIndex: 0 },
  { type: 'checker_started', at: at(1), checker: TESTS_CHECKER, checkerIndex: 1 },
  {
    type: 'tool_use',
    at: at(4),
    checker: ERRORS_CHECKER,
    checkerIndex: 0,
    tool: 'Read',
    path: 'internal/judge/job.go',
  },
  {
    type: 'tool_use',
    at: at(5),
    checker: TESTS_CHECKER,
    checkerIndex: 1,
    tool: 'Read',
    path: 'internal/judge/job_test.go',
  },
  {
    type: 'finding',
    at: at(20),
    checker: ERRORS_CHECKER,
    checkerIndex: 0,
    file: 'internal/judge/job.go',
    line: 88,
    severity: 'block',
    summary: WRITE_ERROR_SUMMARY,
  },
  {
    type: 'text',
    at: at(38),
    checker: ERRORS_CHECKER,
    checkerIndex: 0,
    text: 'Checked every error path of RunJob.',
  },
  {
    type: 'checker_done',
    at: at(42),
    checker: ERRORS_CHECKER,
    checkerIndex: 0,
    cost: 0.12,
    seconds: 41,
  },
  { type: 'checker_started', at: at(42), checker: VIEWS_CHECKER, checkerIndex: 2 },
  {
    type: 'tool_use',
    at: at(45),
    checker: VIEWS_CHECKER,
    checkerIndex: 2,
    tool: 'Read',
    path: 'web/src/features/judge/flow/JudgeFlowView.tsx',
  },
  {
    type: 'finding',
    at: at(50),
    checker: TESTS_CHECKER,
    checkerIndex: 1,
    file: 'internal/judge/job_test.go',
    line: 12,
    severity: 'warn',
    summary: 'the test asserts a constant',
  },
  {
    type: 'checker_done',
    at: at(53),
    checker: TESTS_CHECKER,
    checkerIndex: 1,
    cost: 0.08,
    seconds: 52,
  },
  {
    type: 'finding',
    at: at(90),
    checker: VIEWS_CHECKER,
    checkerIndex: 2,
    file: 'web/src/features/judge/flow/JudgeFlowView.tsx',
    line: 30,
    severity: 'ask',
    summary: 'the view fetches its own data',
  },
  {
    type: 'checker_done',
    at: at(105),
    checker: VIEWS_CHECKER,
    checkerIndex: 2,
    cost: 0.15,
    seconds: 63,
  },
  { type: 'parent_started', at: at(105) },
  { type: 'tool_use', at: at(110), checker: 'parent', tool: 'Read', path: 'internal/judge/job.go' },
  { type: 'verdict', at: at(141), cost: 0.62, verdict: REFUSED_VERDICT },
]

// After this many events the errors checker is done, the tests checker still
// runs and the views checker has not started.
export const MID_RUN_EVENT_COUNT = 7

export const RUNNING_SUMMARY: RunSummary = {
  status: 'running',
  refused: false,
  blocking: 0,
  warnings: 0,
  totalCost: 0,
}

export const REFUSED_SUMMARY: RunSummary = {
  status: 'fail',
  refused: true,
  blocking: 2,
  warnings: 0,
  totalCost: 0.62,
  durationSeconds: 141,
}

export const UNREADABLE_REASON = 'no readable verdict'

export const ERROR_MESSAGE =
  'no readable verdict from the checkers of go-coding-standards: tests after 63 s'

// The tests checker answers without a readable verdict, so the run ends in an
// error verdict before the parent starts.
export const ERROR_VERDICT_EVENTS: RunEvent[] = [
  ...SAMPLE_RUN_EVENTS.slice(0, 13).map((event) =>
    event.type === 'checker_done' && event.checker === TESTS_CHECKER
      ? { ...event, failed: true, reason: UNREADABLE_REASON }
      : event
  ),
  {
    type: 'verdict',
    at: at(106),
    cost: 0.35,
    verdict: { verdict: 'error', violations: null, message: ERROR_MESSAGE, seconds: 63 },
  },
]

export const ERROR_SUMMARY: RunSummary = {
  status: 'error',
  refused: false,
  blocking: 0,
  warnings: 0,
  totalCost: 0.35,
  durationSeconds: 106,
  message: ERROR_MESSAGE,
}

const WARNING_VERDICT: NonNullable<RunEvent['verdict']> = {
  verdict: 'fail',
  violations: [
    {
      file: 'internal/judge/job_test.go',
      line: 12,
      skill: 'go-coding-standards',
      rule: 'Tests catch real bugs',
      why: 'The test asserts a constant.',
      severity: 'warn',
    },
  ],
  seconds: 140,
}

// A fail whose only violation warns: the judge lets the push through.
export const WARNING_ONLY_EVENTS: RunEvent[] = [
  ...SAMPLE_RUN_EVENTS.slice(0, -1),
  { type: 'verdict', at: at(141), cost: 0.62, verdict: WARNING_VERDICT },
]

export const WARNING_ONLY_SUMMARY: RunSummary = {
  ...REFUSED_SUMMARY,
  refused: false,
  blocking: 0,
  warnings: 1,
}
