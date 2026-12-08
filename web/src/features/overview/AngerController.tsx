import { useEffect } from 'react'
import { useGetAngerQuery } from '@api/apiLogic'
import { useBearReaction } from '@components/composite/display/angryBear'
import { logger } from '@shared/utils/logger'
import { AngerView } from './AngerView'

export const AngerController = () => {
  const anger = useGetAngerQuery()

  const { reaction, onReactionEnd } = useBearReaction(anger.data)

  useEffect(() => {
    if (anger.error) logger.error('Failed to load the bear anger', anger.error)
  }, [anger.error])

  return <AngerView anger={anger.data} reaction={reaction} onReactionEnd={onReactionEnd} />
}
