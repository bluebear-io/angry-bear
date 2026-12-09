import { CheckerNodeView } from './CheckerNodeView'
import type { CheckerState } from './types'

const checker: CheckerState = {
  index: 0,
  name: 'go-coding-standards: errors',
  skill: 'go-coding-standards',
  files: 2,
  status: 'running',
  bubbles: [
    { kind: 'tool', text: 'Read internal/judge/job.go', at: '2026-12-08T10:00:04Z' },
    {
      kind: 'finding',
      text: 'internal/judge/job.go:88 the error from os.WriteFile is dropped',
      severity: 'block',
      at: '2026-12-08T10:00:20Z',
    },
    { kind: 'tool', text: 'Grep WriteFile internal/judge', at: '2026-12-08T10:00:24Z' },
    { kind: 'text', text: 'Checked every error path of RunJob.', at: '2026-12-08T10:00:38Z' },
  ],
}

export default {
  Waiting: <CheckerNodeView checker={{ ...checker, status: 'waiting', bubbles: [] }} />,
  Running: <CheckerNodeView checker={checker} />,
  Done: <CheckerNodeView checker={{ ...checker, status: 'done', cost: 0.12, seconds: 41 }} />,
  Failed: (
    <CheckerNodeView
      checker={{
        ...checker,
        status: 'failed',
        cost: 0.2,
        seconds: 63,
        failure: 'no readable verdict',
      }}
    />
  ),
  LongName: (
    <div className="w-72">
      <CheckerNodeView
        checker={{
          ...checker,
          name: 'frontend-coding-standards: Components and hooks, render functions and ordering',
        }}
      />
    </div>
  ),
}
