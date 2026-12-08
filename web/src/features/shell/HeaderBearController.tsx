import { useEffect } from 'react'
import { useGetAngerQuery } from '@api/apiLogic'
import { AngryBearView, useBearReaction } from '@components/composite/display/angryBear'
import { logger } from '@shared/utils/logger'

export const HeaderBearController = () => {
  const anger = useGetAngerQuery()

  const { reaction, onReactionEnd } = useBearReaction(anger.data)

  useEffect(() => {
    if (anger.error) logger.error('Failed to load the bear anger', anger.error)
  }, [anger.error])

  return (
    <AngryBearView
      level={anger.data?.level ?? 'calm'}
      reaction={reaction}
      size="sm"
      onReactionEnd={onReactionEnd}
    />
  )
}
