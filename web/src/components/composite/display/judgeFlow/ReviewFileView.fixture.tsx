import type { ReactNode } from 'react'
import { ReviewFileView } from './ReviewFileView'
import { NO_DIFF_REVIEW, SAMPLE_REVIEW } from './sampleReview'

const [failed, passed] = SAMPLE_REVIEW.files

const frame = (children: ReactNode) => <div className="max-w-3xl p-4">{children}</div>

export default {
  Failed: frame(<ReviewFileView file={failed} skill="errors-wrapped" diffKept />),
  Passed: frame(<ReviewFileView file={passed} skill="errors-wrapped" diffKept />),
  NoDiff: frame(
    <ReviewFileView file={NO_DIFF_REVIEW.files[0]} skill="errors-wrapped" diffKept={false} />
  ),
}
