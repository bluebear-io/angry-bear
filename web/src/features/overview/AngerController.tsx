import { useBearAnger } from '@components/composite/display/angryBear'
import { AngerView } from './AngerView'

export const AngerController = () => {
  const { anger, reaction, onReactionEnd } = useBearAnger()

  return <AngerView anger={anger} reaction={reaction} onReactionEnd={onReactionEnd} />
}
