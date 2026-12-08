import { BubbleView } from './BubbleView'

const at = '2026-12-08T10:00:20Z'

export default {
  Tool: (
    <ol>
      <BubbleView bubble={{ kind: 'tool', text: 'Read internal/judge/job.go', at }} />
    </ol>
  ),
  Text: (
    <ol>
      <BubbleView bubble={{ kind: 'text', text: 'Checked every error path of RunJob.', at }} />
    </ol>
  ),
  Findings: (
    <ol className="flex flex-col gap-2">
      {['block', 'ask', 'warn', 'note'].map((severity) => (
        <BubbleView
          key={severity}
          bubble={{
            kind: 'finding',
            text: 'internal/judge/job.go:88 the error from os.WriteFile is dropped',
            severity,
            at,
          }}
        />
      ))}
    </ol>
  ),
}
