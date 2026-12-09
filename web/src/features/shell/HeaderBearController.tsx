import { useBearAnger } from '@components/composite/display/angryBear'
import { HeaderBearView } from './HeaderBearView'

export const HeaderBearController = () => {
  const { anger, reaction, onReactionEnd } = useBearAnger()

  return <HeaderBearView anger={anger} reaction={reaction} onReactionEnd={onReactionEnd} />
}
