import { HeaderBearView } from './HeaderBearView'

const noop = () => {}

export default {
  Calm: (
    <HeaderBearView
      anger={{ score: 0, level: 'calm', next: 1 }}
      reaction={null}
      onReactionEnd={noop}
    />
  ),
  Angry: (
    <HeaderBearView
      anger={{ score: 7, level: 'angry', next: 10 }}
      reaction={null}
      onReactionEnd={noop}
    />
  ),
  Stomping: (
    <HeaderBearView
      anger={{ score: 8, level: 'angry', next: 10 }}
      reaction="stomp"
      onReactionEnd={noop}
    />
  ),
  Loading: <HeaderBearView anger={undefined} reaction={null} onReactionEnd={noop} />,
}
