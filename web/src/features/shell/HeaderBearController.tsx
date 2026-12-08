import { AngryBearView, useBearAnger } from '@components/composite/display/angryBear'

export const HeaderBearController = () => {
  const { anger, reaction, onReactionEnd } = useBearAnger()

  return (
    <AngryBearView
      level={anger?.level ?? 'calm'}
      reaction={reaction}
      size="sm"
      onReactionEnd={onReactionEnd}
    />
  )
}
