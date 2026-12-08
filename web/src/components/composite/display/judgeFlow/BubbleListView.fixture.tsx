import { BubbleListView } from './BubbleListView'
import type { Bubble } from './types'

const bubbles: Bubble[] = Array.from({ length: 7 }, (_, index) => ({
  kind: 'tool',
  text: `Read internal/judge/file_${index + 1}.go`,
  at: `2026-12-08T10:00:0${index}Z`,
}))

export default {
  Few: <BubbleListView owner="go-coding-standards" bubbles={bubbles.slice(0, 2)} />,
  Many: <BubbleListView owner="go-coding-standards" bubbles={bubbles} />,
  Empty: <BubbleListView owner="go-coding-standards" bubbles={[]} />,
}
