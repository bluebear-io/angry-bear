import { useEffect } from 'react'
import { skipToken } from '@reduxjs/toolkit/query/react'
import { useGetJudgeCheckerReviewQuery } from '@api/apiLogic'
import { CheckerReviewDrawerView } from '@components/composite/display/judgeFlow'
import { logger } from '@shared/utils/logger'
import { toQueryState } from '@shared/utils/queryState'
import type { CheckerState } from '@components/composite/display/judgeFlow'

export type CheckerReviewControllerProps = {
  runId: string
  // The open checker; undefined when the drawer is closed.
  checker: CheckerState | undefined
  model: string | undefined
  onClose: () => void
}

export const CheckerReviewController = ({
  runId,
  checker,
  model,
  onClose,
}: CheckerReviewControllerProps) => {
  const review = useGetJudgeCheckerReviewQuery(
    checker ? { runId, index: checker.index } : skipToken
  )
  const { error } = review

  useEffect(() => {
    if (error) logger.error("Failed to load the checker's review", error)
  }, [error])

  return (
    <CheckerReviewDrawerView
      checker={checker}
      model={model}
      review={toQueryState(review.currentData, [error])}
      onClose={onClose}
    />
  )
}
