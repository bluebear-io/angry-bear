import { flowWires } from './wires'
import { WiresView } from './WiresView'
import type { ReactNode } from 'react'
import type { FlowLayout } from './wires'

const box = (x: number, top: number, bottom: number) => ({ x, top, bottom })

// Three checkers, then one wrapped onto a second row.
const LAYOUT: FlowLayout = {
  width: 600,
  root: box(300, 0, 60),
  checkers: [box(100, 100, 240), box(300, 100, 200), box(500, 100, 220), box(300, 300, 400)],
  parent: box(300, 460, 520),
}

const frame = (children: ReactNode) => <div className="relative h-130 w-150">{children}</div>

export default {
  Checking: frame(
    <WiresView wires={flowWires(LAYOUT, ['running', 'done', 'running', 'waiting'], 'waiting')} />
  ),
  Weighing: frame(
    <WiresView wires={flowWires(LAYOUT, ['done', 'done', 'done', 'done'], 'running')} />
  ),
  Done: frame(<WiresView wires={flowWires(LAYOUT, ['done', 'done', 'done', 'done'], 'done')} />),
}
