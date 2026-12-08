import { FlowNodeView } from './FlowNodeView'
import type { NodeState } from './types'

const parent: NodeState = {
  label: 'Parent judge',
  detail: "Weighs the checkers' findings and gives the verdict",
  status: 'running',
  bubbles: [{ kind: 'tool', text: 'Read internal/judge/job.go', at: '2026-12-08T10:01:50Z' }],
}

export default {
  Root: (
    <FlowNodeView
      node={{
        label: 'Root judge',
        detail: 'Split feat/console-v2 across 3 checkers',
        status: 'done',
        bubbles: [],
      }}
    />
  ),
  ParentWaiting: <FlowNodeView node={{ ...parent, status: 'waiting', bubbles: [] }} />,
  ParentRunning: <FlowNodeView node={parent} />,
  ParentFailed: <FlowNodeView node={{ ...parent, status: 'failed' }} />,
}
