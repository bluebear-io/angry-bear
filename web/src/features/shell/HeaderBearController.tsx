import { useParams } from '@tanstack/react-router'
import { useBearAnger } from '@components/composite/display/angryBear'
import { HeaderBearView } from './HeaderBearView'

export const HeaderBearController = () => {
  // On a judge run page the header bear shows that run.
  const { runId } = useParams({ strict: false })
  const { anger, reaction, onReactionEnd } = useBearAnger(runId)

  return <HeaderBearView anger={anger} reaction={reaction} onReactionEnd={onReactionEnd} />
}
