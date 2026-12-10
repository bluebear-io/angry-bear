import { useState } from 'react'
import { useFixtureSelect } from 'react-cosmos/client'
import { Button } from '@components/base/Button'
import { AngerBarView } from './AngerBarView'
import { AngryBearView } from './AngryBearView'
import type { AngerLevel } from '@api/apiTypes'
import type { BearReaction, BearSize } from './types'

const LEVELS: AngerLevel[] = ['calm', 'grumpy', 'angry', 'furious']
const SIZES: BearSize[] = ['sm', 'lg']
const NO_REACTION = 'none'

// A score and next threshold the server would send at each level.
const SAMPLE_ANGER: Record<AngerLevel, { score: number; next: number }> = {
  calm: { score: 0, next: 1 },
  grumpy: { score: 3, next: 5 },
  angry: { score: 7, next: 10 },
  furious: { score: 12, next: 0 },
}

const LevelFixture = ({ level }: { level: AngerLevel }) => (
  <div className="flex flex-col items-center gap-4 p-8">
    <AngryBearView level={level} reaction={null} size="lg" onReactionEnd={() => {}} />
    <AngerBarView level={level} {...SAMPLE_ANGER[level]} />
  </div>
)

// Plays the reaction once on load and again on Replay, ending on animationend as live.
const ReactionFixture = ({ level, reaction }: { level: AngerLevel; reaction: BearReaction }) => {
  const [playing, setPlaying] = useState<BearReaction | null>(reaction)

  const handleReplay = () => setPlaying(reaction)

  const handleReactionEnd = () => setPlaying(null)

  return (
    <div className="flex flex-col items-center gap-4 p-8">
      <AngryBearView level={level} reaction={playing} size="lg" onReactionEnd={handleReactionEnd} />
      <AngerBarView level={level} {...SAMPLE_ANGER[level]} />
      <Button variant="outline" onClick={handleReplay}>
        Replay
      </Button>
    </div>
  )
}

const Playground = () => {
  const [level] = useFixtureSelect('level', { options: LEVELS, defaultValue: 'grumpy' })
  const [size] = useFixtureSelect('size', { options: SIZES, defaultValue: 'lg' })
  const [reaction, setReaction] = useFixtureSelect('reaction', {
    options: [NO_REACTION, 'stomp', 'celebrate'],
    defaultValue: NO_REACTION,
  })

  const playing = reaction === 'stomp' || reaction === 'celebrate' ? reaction : null

  const handleReactionEnd = () => setReaction(NO_REACTION)

  return (
    <div className="flex flex-col items-center gap-4 p-8">
      <AngryBearView
        level={level}
        reaction={playing}
        size={size}
        onReactionEnd={handleReactionEnd}
      />
      <AngerBarView level={level} {...SAMPLE_ANGER[level]} />
    </div>
  )
}

export default {
  Calm: <LevelFixture level="calm" />,
  Grumpy: <LevelFixture level="grumpy" />,
  Angry: <LevelFixture level="angry" />,
  Furious: <LevelFixture level="furious" />,
  Stomp: <ReactionFixture level="angry" reaction="stomp" />,
  Celebrate: <ReactionFixture level="grumpy" reaction="celebrate" />,
  Playground: <Playground />,
}
