import { Heading } from '@components/base/Heading'
import { Text } from '@components/base/Text'
import { cn } from '@shared/utils/cn'
import { clock, toneDotClass } from './utils'
import type { FeedItem } from './types'

export type LiveFeedViewProps = {
  items: FeedItem[]
  started: string
  // True while the run is still being judged and events stream in.
  live: boolean
}

// Newest first, as the mockup's feed; each line pops in when its event arrives.
export const LiveFeedView = ({ items, started, live }: LiveFeedViewProps) => (
  <aside
    aria-label="Live feed"
    className="bg-card flex min-w-0 flex-col gap-2.5 rounded-xl border p-4"
  >
    <div className="flex items-center justify-between gap-2">
      <Heading as="h2" variant="h4" className="text-sm font-semibold">
        Live feed
      </Heading>
      <div className="flex items-center gap-1.5">
        <div
          aria-hidden
          className={cn('size-1.5 rounded-full', live ? 'bg-success' : 'bg-muted-foreground')}
        />
        <Text as="span" variant="caption">
          {live ? 'streaming the run' : 'recorded run'}
        </Text>
      </div>
    </div>
    {items.length === 0 ? (
      <Text variant="caption">No events yet.</Text>
    ) : (
      <ol className="flex flex-col">
        {[...items].reverse().map((item) => (
          <li
            key={item.seq}
            className="animate-bubble-pop border-border flex gap-2 border-t py-2 motion-reduce:animate-none"
          >
            <Text as="span" size="xs" color="muted" className="shrink-0 font-mono">
              {clock(started, item.at)}
            </Text>
            <div
              aria-hidden
              className={cn('mt-1.5 size-1.5 shrink-0 rounded-full', toneDotClass(item.tone))}
            />
            <Text as="span" size="xs" className="min-w-0 break-words">
              <Text as="span" size="xs" weight="semibold">
                {item.who}
              </Text>{' '}
              <Text as="span" size="xs" color="muted">
                {item.text}
              </Text>
            </Text>
          </li>
        ))}
      </ol>
    )}
  </aside>
)
