import type { ReactNode } from 'react'
import { ReviewCommentView } from './ReviewCommentView'
import { IGNORED_ERROR_RULE, READ_ERROR_WHY } from './sampleReview'

const frame = (children: ReactNode) => <div className="max-w-xl p-4">{children}</div>

export default {
  Block: frame(
    <ReviewCommentView
      comment={{
        line: 11,
        severity: 'block',
        blocks: true,
        rule: IGNORED_ERROR_RULE,
        why: READ_ERROR_WHY,
        evidence: '`data, _ := os.ReadFile(path)`',
      }}
      showLine={false}
    />
  ),
  FileComment: frame(
    <ReviewCommentView
      comment={{
        line: 40,
        severity: 'warn',
        blocks: false,
        rule: 'Docs match the code.',
        why: 'The doc still says LoadConfig never fails.',
      }}
      showLine
    />
  ),
  FindingLine: frame(
    <ReviewCommentView
      comment={{ line: 6, severity: 'block', blocks: true, rule: 'Test asserts nothing' }}
      showLine={false}
    />
  ),
}
