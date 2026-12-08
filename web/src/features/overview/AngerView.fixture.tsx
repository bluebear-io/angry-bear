import { AngerView } from './AngerView'

export default {
  Grumpy: (
    <AngerView
      anger={{
        projectRoot: '/work/api',
        score: 3,
        level: 'grumpy',
        next: 5,
        lastViolationAt: '2026-12-09T10:00:00Z',
      }}
      reaction={null}
      onReactionEnd={() => {}}
    />
  ),
  Loading: <AngerView anger={undefined} reaction={null} onReactionEnd={() => {}} />,
}
