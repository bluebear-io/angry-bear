import type { JudgeModel, Run, RunEvent, RunMeta, RunSummary } from '@api/apiTypes'

// A three-checker run in the shape the judge records (see ~/.angry-bear/judge/runs):
// sessions read the judge's patch of the change, outside the checkout, then
// the repository's own files.

export const TOP = '/Users/dev/work/acme-api'
const PATCH = '/Users/dev/.angry-bear/judge/change-30f05d7b2c4440a8'

export const ERRORS_CHECKER = 'errors-wrapped'
export const TESTS_CHECKER = 'go-tests: table tests'
export const DOCS_CHECKER = 'docs-standards'

export const ERRORS_FILES = ['config.go', 'internal/loader/loader.go']
export const TESTS_FILES = ['config_test.go']
export const DOCS_FILES = ['README.md', 'docs/config.md']

const checker = (skill: string, name: string, files: string[], diff: number) => ({
  skill,
  aspect: { skill, name, text: '' },
  files: files.map((path) => ({ path, skills: [skill] })),
  diffFile: `${PATCH}-${diff}.patch`,
})

export const SAMPLE_RUN_META: RunMeta = {
  id: '20261209T092320Z-97cb8d',
  top: TOP,
  branch: 'feature/read-config',
  session: 'demo-judge-1',
  started: '2026-12-09T09:23:20Z',
  checkerModel: 'claude-sonnet-5-5',
  parentModel: 'claude-opus-5-5',
  checkerEffort: 'low',
  parentEffort: 'high',
  checkers: [
    checker('errors-wrapped', ERRORS_CHECKER, ERRORS_FILES, 0),
    checker('go-tests', TESTS_CHECKER, TESTS_FILES, 1),
    checker('docs-standards', DOCS_CHECKER, DOCS_FILES, 2),
  ],
}

const at = (second: number) =>
  new Date(Date.parse(SAMPLE_RUN_META.started) + second * 1000).toISOString()

type CheckerEvent = Omit<RunEvent, 'at' | 'checker' | 'checkerIndex'>

const NAMES = [ERRORS_CHECKER, TESTS_CHECKER, DOCS_CHECKER]

const of = (index: number, second: number, event: CheckerEvent): RunEvent => ({
  ...event,
  at: at(second),
  checker: NAMES[index],
  checkerIndex: index,
})

export const READ_ERROR_SUMMARY = 'os.ReadFile error discarded with `_`'
export const PARENT_SAYS = 'Two blocks with evidence in config.go; the stale doc is a warning.'

export const REFUSED_VERDICT: NonNullable<RunEvent['verdict']> = {
  verdict: 'fail',
  violations: [
    {
      file: 'config.go',
      line: 11,
      skill: 'errors-wrapped',
      rule: 'Never ignore a returned error: assign it and handle it.',
      why: '`data, _ := os.ReadFile(path)` throws away the read error, so a missing file gives back an empty Config.',
      evidence: 'config.go:11 `data, _ := os.ReadFile(path)`',
      severity: 'block',
    },
    {
      file: 'config.go',
      line: 13,
      skill: 'errors-wrapped',
      rule: 'Never ignore a returned error: assign it and handle it.',
      why: 'The error json.Unmarshal returns is never handled, so malformed JSON gives back a zero Config.',
      evidence: 'config.go:13 `json.Unmarshal(data, &c)`',
      severity: 'block',
    },
    {
      file: 'docs/config.md',
      line: 4,
      skill: 'docs-standards',
      rule: 'Docs match the code.',
      why: 'The doc still says LoadConfig never fails.',
      severity: 'warn',
    },
  ],
  seconds: 28,
}

// A refused run, in the order the judge recorded it. Two checkers run at
// once; the docs checker starts when the tests checker is done.
export const SAMPLE_RUN_EVENTS: RunEvent[] = [
  of(0, 0, { type: 'checker_started' }),
  of(1, 0, { type: 'checker_started' }),
  of(0, 5, { type: 'tool_use', tool: 'Read', path: `${PATCH}-0.patch` }),
  of(1, 5, { type: 'tool_use', tool: 'Read', path: `${PATCH}-1.patch` }),
  of(0, 7, { type: 'tool_use', tool: 'Read', path: `${TOP}/config.go` }),
  of(1, 9, { type: 'text', text: 'config_test.go covers the missing-file and bad-JSON cases.' }),
  of(1, 10, { type: 'checker_done', cost: 0.0812, seconds: 10 }),
  of(2, 10, { type: 'checker_started' }),
  of(0, 11, {
    type: 'finding',
    file: 'config.go',
    line: 11,
    severity: 'block',
    summary: READ_ERROR_SUMMARY,
  }),
  of(0, 11, {
    type: 'finding',
    file: 'config.go',
    line: 13,
    severity: 'block',
    summary: 'json.Unmarshal error ignored',
  }),
  of(2, 13, { type: 'tool_use', tool: 'Read', path: `${PATCH}-2.patch` }),
  of(0, 13, { type: 'checker_done', cost: 0.1241, seconds: 13 }),
  of(2, 16, {
    type: 'finding',
    file: 'docs/config.md',
    line: 4,
    severity: 'warn',
    summary: 'the doc still says LoadConfig never fails',
  }),
  of(2, 18, { type: 'checker_done', cost: 0.0903, seconds: 8 }),
  { type: 'parent_started', at: at(18) },
  { type: 'tool_use', at: at(22), checker: 'parent', tool: 'Read', path: `${PATCH}.patch` },
  { type: 'tool_use', at: at(24), checker: 'parent', tool: 'Read', path: `${TOP}/config.go` },
  { type: 'text', at: at(30), checker: 'parent', text: PARENT_SAYS },
  { type: 'verdict', at: at(34), cost: 0.8306, verdict: REFUSED_VERDICT },
]

// After this many events the tests checker is done, the errors checker still
// runs and the docs checker has not started.
export const MID_RUN_EVENT_COUNT = 7

export const PARENT_RUNNING_EVENT_COUNT = SAMPLE_RUN_EVENTS.length - 1

export const RUNNING_SUMMARY: RunSummary = {
  status: 'running',
  refused: false,
  blocking: 0,
  warnings: 0,
  totalCost: 0.0812,
}

export const REFUSED_SUMMARY: RunSummary = {
  status: 'fail',
  refused: true,
  blocking: 2,
  warnings: 1,
  refusing: [0, 1],
  totalCost: 0.8306,
  durationSeconds: 34,
}

export const OVERRIDDEN_SUMMARY: RunSummary = {
  status: 'overridden',
  refused: false,
  blocking: 0,
  warnings: 0,
  totalCost: 0,
  overridden: 2,
}

export const UNREADABLE_REASON = 'no readable verdict'

export const ERROR_MESSAGE = 'no readable verdict from the checkers of go-tests after 10 s'

// The tests checker answers without a readable verdict, so the run ends in an
// error verdict before the parent starts.
export const ERROR_VERDICT_EVENTS: RunEvent[] = [
  ...SAMPLE_RUN_EVENTS.slice(0, 14).map((event) =>
    event.type === 'checker_done' && event.checkerIndex === 1
      ? { ...event, failed: true, reason: UNREADABLE_REASON }
      : event
  ),
  {
    type: 'verdict',
    at: at(19),
    cost: 0.2956,
    verdict: { verdict: 'error', violations: null, message: ERROR_MESSAGE, seconds: 19 },
  },
]

export const ERROR_SUMMARY: RunSummary = {
  status: 'error',
  refused: false,
  blocking: 0,
  warnings: 0,
  totalCost: 0.2956,
  durationSeconds: 19,
  message: ERROR_MESSAGE,
}

const WARNING_VERDICT: NonNullable<RunEvent['verdict']> = {
  verdict: 'fail',
  violations: [REFUSED_VERDICT.violations?.[2]].filter((violation) => violation !== undefined),
  seconds: 28,
}

// A fail whose only violation warns: the judge lets the push through.
export const WARNING_ONLY_EVENTS: RunEvent[] = [
  ...SAMPLE_RUN_EVENTS.slice(0, -1),
  { type: 'verdict', at: at(34), cost: 0.8306, verdict: WARNING_VERDICT },
]

export const WARNING_ONLY_SUMMARY: RunSummary = {
  ...REFUSED_SUMMARY,
  refused: false,
  blocking: 0,
  warnings: 1,
  refusing: [],
}

const PASS_VERDICT: NonNullable<RunEvent['verdict']> = {
  verdict: 'pass',
  violations: [],
  seconds: 28,
}

export const PASSED_EVENTS: RunEvent[] = [
  ...SAMPLE_RUN_EVENTS.slice(0, -1),
  { type: 'verdict', at: at(34), cost: 0.8306, verdict: PASS_VERDICT },
]

export const PASSED_SUMMARY: RunSummary = {
  ...REFUSED_SUMMARY,
  status: 'pass',
  refused: false,
  blocking: 0,
  warnings: 0,
  refusing: [],
}

export const SAMPLE_JUDGE_MODELS: JudgeModel[] = [
  { id: 'claude-opus-5-5', name: 'Opus 5.5' },
  { id: 'claude-sonnet-5-5', name: 'Sonnet 5.5' },
]

export const sampleRun = (events: RunEvent[], summary: RunSummary): Run => ({
  meta: SAMPLE_RUN_META,
  events,
  summary,
  project: 'acme/api',
  projectName: 'acme/api',
  judgeModels: SAMPLE_JUDGE_MODELS,
  anger: { score: 0, level: 'calm', next: 1 },
})

// The errors checker warns on loader.go, which the parent judge's verdict
// leaves out: the real run's case of a finding the parent dropped.
export const DROPPED_FINDING_SUMMARY = 'Load result is returned without a check'

export const withDroppedFinding = (events: RunEvent[]): RunEvent[] => {
  const done = events.findIndex(
    (event) => event.type === 'checker_done' && event.checkerIndex === 0
  )
  const dropped = of(0, 12, {
    type: 'finding',
    file: 'internal/loader/loader.go',
    line: 12,
    severity: 'warn',
    summary: DROPPED_FINDING_SUMMARY,
  })
  return [...events.slice(0, done), dropped, ...events.slice(done)]
}

// A run of a repository with no files mapped to skills: no checkers, the
// parent judges the push against the instruction files alone.
export const ROOT_ONLY_META: RunMeta = {
  ...SAMPLE_RUN_META,
  id: '20261209T101500Z-4e1a2c',
  checkers: null,
  rootOnly: true,
  skippedFiles: ['package-lock.json', 'gen/api.go'],
}

export const ROOT_ONLY_SAYS = 'config.go follows AGENTS.md: every error is wrapped.'

export const ROOT_ONLY_EVENTS: RunEvent[] = [
  { type: 'parent_started', at: at(0) },
  { type: 'tool_use', at: at(3), checker: 'parent', tool: 'Read', path: `${PATCH}.patch` },
  { type: 'tool_use', at: at(6), checker: 'parent', tool: 'Read', path: `${TOP}/config.go` },
  { type: 'text', at: at(11), checker: 'parent', text: ROOT_ONLY_SAYS },
  { type: 'verdict', at: at(14), cost: 0.4123, verdict: PASS_VERDICT },
]

// After this many events the parent still judges.
export const ROOT_ONLY_RUNNING_EVENT_COUNT = ROOT_ONLY_EVENTS.length - 1

export const ROOT_ONLY_SUMMARY: RunSummary = {
  ...PASSED_SUMMARY,
  refusing: [],
  totalCost: 0.4123,
  durationSeconds: 14,
}
