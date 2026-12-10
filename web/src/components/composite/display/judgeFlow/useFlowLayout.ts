import { useCallback, useLayoutEffect, useRef, useState } from 'react'
import type { FlowLayout, NodeBox } from './wires'

const boxOf = (element: Element | null, origin: DOMRect): NodeBox => {
  const rect = element?.getBoundingClientRect()
  if (!rect) return { x: 0, top: 0, bottom: 0 }
  return {
    x: rect.left - origin.left + rect.width / 2,
    top: rect.top - origin.top,
    bottom: rect.bottom - origin.top,
  }
}

// Measures the flow's nodes (marked data-flow-node) so the wires meet them at
// any width; measures again whenever the flow or a node changes size, as a
// new bubble or a wrapped row does.
export const useFlowLayout = (nodeCount: number) => {
  const ref = useRef<HTMLDivElement>(null)
  const [layout, setLayout] = useState<FlowLayout | undefined>(undefined)

  const measure = useCallback(() => {
    const container = ref.current
    if (!container) return
    const origin = container.getBoundingClientRect()
    const find = (kind: string) => container.querySelectorAll(`[data-flow-node="${kind}"]`)
    setLayout({
      width: origin.width,
      root: boxOf(find('root')[0] ?? null, origin),
      checkers: Array.from(find('checker'), (element) => boxOf(element, origin)),
      parent: boxOf(find('parent')[0] ?? null, origin),
    })
  }, [])

  useLayoutEffect(() => {
    const container = ref.current
    if (!container) return
    measure()
    const observer = new ResizeObserver(measure)
    observer.observe(container)
    container.querySelectorAll('[data-flow-node]').forEach((node) => observer.observe(node))
    return () => observer.disconnect()
  }, [measure, nodeCount])

  return { ref, layout }
}
