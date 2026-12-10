import { AngerBarView, AngryBearView } from '@components/composite/display/angryBear'
import type { Anger } from '@api/apiTypes'
import type { BearReaction } from '@components/composite/display/angryBear'

export type HeaderBearViewProps = {
  // Undefined while loading or after a failed load: a calm bear with no bar.
  anger: Anger | undefined
  reaction: BearReaction | null
  onReactionEnd: () => void
}

export const HeaderBearView = ({ anger, reaction, onReactionEnd }: HeaderBearViewProps) => (
  <section aria-label="Header bear" className="flex items-center gap-3">
    <AngryBearView
      level={anger?.level ?? 'calm'}
      reaction={reaction}
      size="sm"
      onReactionEnd={onReactionEnd}
    />
    {anger && <AngerBarView score={anger.score} level={anger.level} next={anger.next} size="sm" />}
  </section>
)
