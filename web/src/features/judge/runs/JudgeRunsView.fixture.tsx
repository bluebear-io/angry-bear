import {
  ERROR_SUMMARY,
  OVERRIDDEN_SUMMARY,
  REFUSED_SUMMARY,
  RUNNING_SUMMARY,
  SAMPLE_RUN_META,
  WARNING_ONLY_SUMMARY,
} from '@components/composite/display/judgeFlow/sampleRun'
import { FixtureRouter } from '@test/fixtureRouter'
import { JudgeRunsView } from './JudgeRunsView'
import type { RunListItem, RunSummary } from '@api/apiTypes'

const run = (id: string, started: string, summary: RunSummary): RunListItem => ({
  ...SAMPLE_RUN_META,
  project: 'github.com/bluebear-io/angry-bear',
  id,
  started,
  summary,
})

const runs: RunListItem[] = [
  { ...run('r6', '2026-12-08T10:25:00Z', OVERRIDDEN_SUMMARY), checkers: null },
  run('r5', '2026-12-08T10:20:00Z', RUNNING_SUMMARY),
  run('r4', '2026-12-08T10:15:00Z', REFUSED_SUMMARY),
  run('r3', '2026-12-08T10:10:00Z', WARNING_ONLY_SUMMARY),
  run('r2', '2026-12-08T10:05:00Z', {
    ...REFUSED_SUMMARY,
    status: 'pass',
    refused: false,
    blocking: 0,
  }),
  run('r1', '2026-12-08T10:00:00Z', ERROR_SUMMARY),
  {
    ...run('r0', '2026-12-08T09:00:00Z', REFUSED_SUMMARY),
    top: '/Users/dev/work/a-very-long-workspace-name/with-nested-directories/angry-bear-console-v2',
    branch: 'feat/a-really-long-branch-name-that-does-not-fit-in-its-column',
  },
]

const single = { showProject: false, projectNames: {} }

export default {
  Populated: (
    <FixtureRouter>
      <JudgeRunsView runs={{ kind: 'ready', data: runs }} {...single} />
    </FixtureRouter>
  ),
  SeveralProjects: (
    <FixtureRouter>
      <JudgeRunsView
        runs={{ kind: 'ready', data: runs }}
        showProject
        projectNames={{ 'github.com/bluebear-io/angry-bear': 'angry-bear' }}
      />
    </FixtureRouter>
  ),
  Empty: (
    <FixtureRouter>
      <JudgeRunsView runs={{ kind: 'ready', data: [] }} {...single} />
    </FixtureRouter>
  ),
  Loading: (
    <FixtureRouter>
      <JudgeRunsView runs={{ kind: 'loading' }} {...single} />
    </FixtureRouter>
  ),
  Failed: (
    <FixtureRouter>
      <JudgeRunsView
        runs={{ kind: 'error', message: 'listing judge runs: permission denied' }}
        {...single}
      />
    </FixtureRouter>
  ),
}
