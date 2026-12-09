import { CheckerNodeView } from './CheckerNodeView'
import type { CheckerState } from './types'

const checker: CheckerState = {
  index: 0,
  name: 'errors-wrapped',
  skill: 'errors-wrapped',
  files: ['config.go', 'internal/loader/loader.go'],
  status: 'running',
  bubble: { text: 'Reading config.go', tone: 'neutral', seq: 4 },
  findings: [],
}

const findings = [
  {
    file: 'config.go',
    line: 11,
    severity: 'block',
    summary: 'os.ReadFile error discarded with `_`',
  },
  { file: 'config.go', line: 13, severity: 'block', summary: 'json.Unmarshal error ignored' },
]

export default {
  Waiting: (
    <CheckerNodeView
      checker={{ ...checker, status: 'waiting', bubble: undefined }}
      model="sonnet"
    />
  ),
  Checking: <CheckerNodeView checker={checker} model="sonnet" />,
  Blocks: (
    <CheckerNodeView
      checker={{
        ...checker,
        status: 'done',
        cost: 0.12,
        seconds: 13,
        findings,
        bubble: { text: 'config.go:13 json.Unmarshal error ignored', tone: 'block', seq: 9 },
      }}
      model="sonnet"
    />
  ),
  Pass: (
    <CheckerNodeView
      checker={{
        ...checker,
        status: 'done',
        cost: 0.08,
        seconds: 10,
        bubble: { text: 'config_test.go covers the missing-file case.', tone: 'neutral', seq: 5 },
      }}
      model="sonnet"
    />
  ),
  Failed: (
    <CheckerNodeView
      checker={{
        ...checker,
        status: 'failed',
        cost: 0.2,
        seconds: 63,
        failure: 'no readable verdict',
      }}
      model={undefined}
    />
  ),
  AspectName: (
    <CheckerNodeView
      checker={{ ...checker, name: 'go-tests: table tests and helpers', skill: 'go-tests' }}
      model="sonnet"
    />
  ),
}
