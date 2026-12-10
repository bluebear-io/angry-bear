import { AngerBarView, AngryBearView } from '@components/composite/display/angryBear'
import type { Anger } from '@api/apiTypes'
import type { BearReaction } from '@components/composite/display/angryBear'

export type AngerViewProps = {
  // Undefined while loading or after a failed load: a calm bear with no bar.
  anger: Anger | undefined
  reaction: BearReaction | null
  onReactionEnd: () => void
}

export const AngerView = ({ anger, reaction, onReactionEnd }: AngerViewProps) => (
  <section aria-label="Bear" className="flex flex-col items-center gap-3">
    <AngryBearView
      level={anger?.level ?? 'calm'}
      reaction={reaction}
      size="lg"
      onReactionEnd={onReactionEnd}
    />
    {anger && <AngerBarView score={anger.score} level={anger.level} next={anger.next} />}
  </section>
)
