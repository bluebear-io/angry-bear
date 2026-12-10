import { Text } from '@components/base/Text'
import { cn } from '@shared/utils/cn'
import { DROPPED_LABEL } from './consts'
import { commentTone, shortRule } from './review'
import { tagToneClass, toneBorderClass } from './utils'
import type { ReviewComment } from '@api/apiTypes'

export type ReviewCommentViewProps = {
  comment: ReviewComment
  // Shown for a file comment, whose line is not in the diff.
  showLine: boolean
}

export const ReviewCommentView = ({ comment, showLine }: ReviewCommentViewProps) => {
  const tone = commentTone(comment)
  const name = shortRule(comment.rule)
  return (
    <article
      aria-label={`${comment.dropped ? 'Dropped finding' : 'Finding'}: ${name}`}
      className={cn(
        'bg-card flex flex-col gap-1.5 rounded-md border border-l-4 p-3',
        comment.dropped ? 'border-border opacity-70' : toneBorderClass(tone)
      )}
    >
      <div className="flex items-baseline gap-2">
        <Text
          as="span"
          size="xs"
          weight="bold"
          className={cn('shrink-0 rounded px-1.5 uppercase', tagToneClass(tone))}
        >
          {comment.severity ?? (comment.blocks ? 'block' : 'warn')}
        </Text>
        <Text as="p" variant="bodySmall" className="min-w-0 break-words">
          <Text as="strong" variant="bodySmall" weight="semibold" title={comment.rule}>
            {name}
          </Text>
          {showLine && comment.line !== undefined && (
            <Text as="span" size="sm" color="muted" className="font-mono">
              {' '}
              (line {comment.line})
            </Text>
          )}
          {comment.dropped && (
            <Text as="span" size="sm" color="muted" className="italic">
              {' '}
              · {DROPPED_LABEL}
            </Text>
          )}
          {comment.why && (
            <Text as="span" variant="bodySmall" color="muted">
              {' '}
              — {comment.why}
            </Text>
          )}
        </Text>
      </div>
      {comment.evidence && (
        <Text as="p" size="xs" color="muted" className="font-mono break-words">
          {comment.evidence}
        </Text>
      )}
    </article>
  )
}
