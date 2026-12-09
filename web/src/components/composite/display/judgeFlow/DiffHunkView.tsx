import { Fragment } from 'react'
import { Text } from '@components/base/Text'
import { cn } from '@shared/utils/cn'
import { ReviewCommentView } from './ReviewCommentView'
import type { ReviewLine } from '@api/apiTypes'

export type DiffHunkViewProps = {
  path: string
  header: string
  lines: ReviewLine[]
}

const LINE_CLASS: Record<ReviewLine['kind'], string> = {
  added: 'bg-success/10',
  removed: 'bg-severity-critical/10',
  context: '',
}

const SIGN: Record<ReviewLine['kind'], string> = { added: '+', removed: '-', context: ' ' }

// One hunk, unified, numbered by the new file; a finding sits right under the
// line it names, as a review comment does.
export const DiffHunkView = ({ path, header, lines }: DiffHunkViewProps) => {
  const renderLine = (line: ReviewLine, index: number) => (
    <Fragment key={index}>
      <div
        data-kind={line.kind}
        className={cn('flex font-mono text-xs leading-5', LINE_CLASS[line.kind])}
      >
        <Text
          as="span"
          size="xs"
          color="muted"
          className="w-12 shrink-0 pr-2 text-right select-none"
        >
          {line.new ?? ''}
        </Text>
        <Text as="span" size="xs" color="muted" className="w-4 shrink-0 select-none">
          {SIGN[line.kind]}
        </Text>
        <Text as="span" size="xs" className="min-w-0 pr-4 break-all whitespace-pre-wrap">
          {line.text}
        </Text>
      </div>
      {line.comments && line.comments.length > 0 && (
        <div
          aria-label={`Comments on ${path} line ${line.new}`}
          className="bg-page-canvas flex flex-col gap-2 border-y px-3 py-2 font-sans"
        >
          {line.comments.map((comment, commentIndex) => (
            <ReviewCommentView key={commentIndex} comment={comment} showLine={false} />
          ))}
        </div>
      )}
    </Fragment>
  )

  return (
    <div className="flex flex-col">
      <Text
        as="div"
        size="xs"
        color="muted"
        className="bg-muted/60 border-y px-3 py-1 font-mono break-all"
      >
        {header}
      </Text>
      {lines.map(renderLine)}
    </div>
  )
}
