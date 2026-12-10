import { FlowNodeView } from './FlowNodeView'

export default {
  RootPlanning: (
    <FlowNodeView
      kind="root"
      title="Root judge"
      detail="reads the push, splits it by skill"
      status="running"
      tone="pass"
      bubble={undefined}
    />
  ),
  RootDone: (
    <FlowNodeView
      kind="root"
      title="Root judge"
      detail="reads the push, splits it by skill"
      status="done"
      tone="pass"
      bubble={{
        text: '5 files fall under 3 skills. Sending out 3 checkers.',
        tone: 'neutral',
        seq: -1,
      }}
    />
  ),
  ParentWeighing: (
    <FlowNodeView
      kind="parent"
      title="Parent judge · verdict"
      detail="opus · weighs findings, drops duplicates"
      status="running"
      tone="neutral"
      bubble={{ text: 'Reading config.go', tone: 'neutral', seq: 16 }}
    />
  ),
  ParentRefused: (
    <FlowNodeView
      kind="parent"
      title="Parent judge · verdict"
      detail="opus · weighs findings, drops duplicates"
      status="done"
      tone="block"
      bubble={{ text: 'Two blocks with evidence in config.go.', tone: 'neutral', seq: 17 }}
      stats="$0.54 · 16 s"
    />
  ),
}
