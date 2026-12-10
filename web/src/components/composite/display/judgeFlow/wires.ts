import type { FlowStatus } from './types'

// A node's horizontal center and vertical extent, relative to the flow's box.
export type NodeBox = { x: number; top: number; bottom: number }

export type FlowLayout = {
  width: number
  root: NodeBox
  checkers: NodeBox[]
  parent: NodeBox
}

export type WireState = 'idle' | 'lit' | 'active'

export type Wire = { id: string; x1: number; y1: number; x2: number; y2: number; state: WireState }

// How far a row's bus runs from the row it feeds; the rows' gap must hold two.
const BUS_OFFSET = 14
// The gutters the trunks run down when the checkers wrap into several rows.
const GUTTER = 6

const rowsOf = (checkers: NodeBox[]): number[][] => {
  const rows: number[][] = []
  checkers.forEach((box, index) => {
    const row = rows.find((indexes) => Math.abs(checkers[indexes[0]].top - box.top) < 1)
    if (row) row.push(index)
    else rows.push([index])
  })
  return rows.sort((a, b) => checkers[a[0]].top - checkers[b[0]].top)
}

const wireState = (active: boolean, lit: boolean): WireState =>
  active ? 'active' : lit ? 'lit' : 'idle'

// A root-only run's one wire: from the root straight to the parent.
export const rootOnlyWires = (layout: FlowLayout, parent: FlowStatus): Wire[] => [
  {
    id: 'root-stem',
    x1: layout.root.x,
    y1: layout.root.bottom,
    x2: layout.parent.x,
    y2: layout.parent.top,
    state: wireState(parent === 'running', parent !== 'waiting'),
  },
]

// The tree's wires: the root's stem to a bus over each row of checkers and a
// drop to each; from each checker a drop to a bus under its row and on to the
// parent. Several rows are joined by a trunk in the left gutter (the split)
// and one in the right gutter (the merge), so no wire crosses a card. A wire
// flows only while the session it feeds is running.
export const flowWires = (
  layout: FlowLayout,
  checkers: FlowStatus[],
  parent: FlowStatus
): Wire[] => {
  const { root, parent: parentBox, width } = layout
  const rows = rowsOf(layout.checkers)
  if (rows.length === 0) return []
  const boxes = layout.checkers
  const xs = (row: number[]) => row.map((index) => boxes[index].x)
  const rowTop = (row: number[]) => Math.min(...row.map((index) => boxes[index].top))
  const rowBottom = (row: number[]) => Math.max(...row.map((index) => boxes[index].bottom))
  const several = rows.length > 1
  const left = GUTTER
  const right = width - GUTTER

  const anyRunning = checkers.includes('running')
  const split = wireState(
    anyRunning,
    checkers.some((status) => status !== 'waiting')
  )
  const merge = wireState(parent === 'running', parent !== 'waiting')

  const wires: Wire[] = []
  const add = (id: string, x1: number, y1: number, x2: number, y2: number, state: WireState) =>
    wires.push({ id, x1, y1, x2, y2, state })

  const splitBus = rows.map((row, r) =>
    r === 0 ? (root.bottom + rowTop(row)) / 2 : rowTop(row) - BUS_OFFSET
  )
  const last = rows.length - 1
  const mergeBus = rows.map((row, r) =>
    r === last ? (rowBottom(row) + parentBox.top) / 2 : rowBottom(row) + BUS_OFFSET
  )

  add('split-stem', root.x, root.bottom, root.x, splitBus[0], split)
  if (several) add('split-trunk', left, splitBus[0], left, splitBus[last], split)
  rows.forEach((row, r) => {
    const ends = [...xs(row), ...(r === 0 ? [root.x] : []), ...(several ? [left] : [])]
    add(`split-bus-${r}`, Math.min(...ends), splitBus[r], Math.max(...ends), splitBus[r], split)
    row.forEach((index) => {
      const box = boxes[index]
      const status = checkers[index]
      add(
        `split-drop-${index}`,
        box.x,
        splitBus[r],
        box.x,
        box.top,
        wireState(status === 'running', status !== 'waiting')
      )
      add(`merge-drop-${index}`, box.x, box.bottom, box.x, mergeBus[r], merge)
    })
    const mergeEnds = [
      ...xs(row),
      ...(r === last ? [parentBox.x] : []),
      ...(several ? [right] : []),
    ]
    add(
      `merge-bus-${r}`,
      Math.min(...mergeEnds),
      mergeBus[r],
      Math.max(...mergeEnds),
      mergeBus[r],
      merge
    )
  })
  if (several) add('merge-trunk', right, mergeBus[0], right, mergeBus[last], merge)
  add('merge-stem', parentBox.x, mergeBus[last], parentBox.x, parentBox.top, merge)
  return wires
}
