import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@components/base/Sheet'
import { Text } from '@components/base/Text'
import { QueryStateView } from '@components/composite/display/QueryStateView'
import { cn } from '@shared/utils/cn'
import { NO_DIFF_NOTE } from './consts'
import { checkerStatus, reviewCounts } from './review'
import { ReviewFileView } from './ReviewFileView'
import { money, tagToneClass, toneTextClass } from './utils'
import type { CheckerReview } from '@api/apiTypes'
import type { QueryState } from '@shared/utils/queryState'
import type { CheckerState } from './types'

export type CheckerReviewDrawerViewProps = {
  // The checker whose review is open; undefined when the drawer is closed.
  checker: CheckerState | undefined
  // The checkers' model and effort, when the run recorded them.
  model: string | undefined
  review: QueryState<CheckerReview>
  onClose: () => void
}

// A checker's work as a local pull request review: each file it was given,
// its diff, and the findings under the lines they name.
export const CheckerReviewDrawerView = ({
  checker,
  model,
  review,
  onClose,
}: CheckerReviewDrawerViewProps) => {
  const renderHeader = (current: CheckerState) => {
    const status = checkerStatus(current)
    const stats = [
      model ? `${model} checker` : 'checker',
      current.cost !== undefined && money(current.cost),
      current.seconds !== undefined && `${current.seconds} s`,
      review.kind === 'ready' && reviewCounts(review.data),
    ]
      .filter(Boolean)
      .join(' · ')
    return (
      <SheetHeader>
        <div className="flex flex-wrap items-center gap-2">
          <SheetTitle className="break-words">{current.skill}</SheetTitle>
          <Text
            as="span"
            size="xs"
            weight="bold"
            className={cn(
              'rounded px-1.5 uppercase',
              status.tone === 'neutral' ? 'text-flow-active bg-muted' : tagToneClass(status.tone),
              status.tone === 'pass' && toneTextClass('pass')
            )}
          >
            {status.text}
          </Text>
        </div>
        {current.name !== current.skill && (
          <Text variant="caption" className="break-words">
            {current.name}
          </Text>
        )}
        <SheetDescription>{stats}</SheetDescription>
        {review.kind === 'ready' && review.data.rule && (
          <div className="flex flex-col gap-1">
            <Text variant="caption" weight="semibold">
              Judged against
            </Text>
            <Text
              as="p"
              size="xs"
              className="bg-page-canvas max-h-40 overflow-y-auto rounded-md border p-2 break-words whitespace-pre-wrap"
            >
              {review.data.rule}
            </Text>
          </div>
        )}
      </SheetHeader>
    )
  }

  const renderReview = (data: CheckerReview) => (
    <div className="flex flex-col gap-3">
      {!data.diffKept && (
        <Text variant="bodySmall" color="muted" className="bg-page-canvas rounded-md border p-2">
          {NO_DIFF_NOTE}
        </Text>
      )}
      {data.files.map((file) => (
        <ReviewFileView key={file.path} file={file} skill={data.skill} diffKept={data.diffKept} />
      ))}
    </div>
  )

  return (
    <Sheet open={checker !== undefined} onOpenChange={(open) => !open && onClose()}>
      <SheetContent>
        {checker && renderHeader(checker)}
        <div className="min-h-0 flex-1 overflow-y-auto p-4">
          <QueryStateView
            state={review}
            loadingMessage="Loading the checker's review..."
            emptyMessage="This checker was given no files."
            isEmpty={(data) => data.files.length === 0}
          >
            {renderReview}
          </QueryStateView>
        </div>
      </SheetContent>
    </Sheet>
  )
}
