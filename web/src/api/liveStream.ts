import { useEffect } from 'react'
import { apiLogic } from '@api/apiLogic'
import { camelizeKeys } from '@api/utils/keys'
import { useAppDispatch } from '@store/hooks'
import { logger } from '@shared/utils/logger'
import type { StreamMessageName, StreamMessages } from '@api/apiTypes'
import type { AppDispatch } from '@store/hooks'

const STREAM_URL = '/api/stream'

const MESSAGE_NAMES = [
  'snapshot',
  'projects',
  'event',
  'run',
  'run_event',
  'anger',
] as const satisfies readonly StreamMessageName[]

const isObject = (value: unknown): value is object => typeof value === 'object' && value !== null

const hasString = (value: unknown, key: string): boolean =>
  isObject(value) && key in value && typeof (value as Record<string, unknown>)[key] === 'string'

// Cheap shape guards: enough to reject a message that would corrupt the cache.
const isValid: { [N in StreamMessageName]: (value: unknown) => boolean } = {
  snapshot: (v) => isObject(v) && typeof (v as Record<string, unknown>).runsDirReady === 'boolean',
  projects: (v) => isObject(v) && !Array.isArray(v),
  event: (v) => isObject(v) && !Array.isArray(v),
  run: (v) => hasString(v, 'id') && isObject((v as Record<string, unknown>).summary),
  run_event: (v) => hasString(v, 'runId') && isObject((v as Record<string, unknown>).event),
  anger: (v) => isObject(v) && !Array.isArray(v),
}

const parseMessage = <N extends StreamMessageName>(
  name: N,
  data: string
): StreamMessages[N] | null => {
  let payload: unknown
  try {
    payload = camelizeKeys(JSON.parse(data))
  } catch (error) {
    logger.error(`Malformed ${name} stream message`, error)
    return null
  }
  if (!isValid[name](payload)) {
    logger.error(`Unexpected ${name} stream message shape`, payload)
    return null
  }
  return payload as StreamMessages[N]
}

const applyMessage = <N extends StreamMessageName>(
  dispatch: AppDispatch,
  name: N,
  message: StreamMessages[N]
): void => {
  const { util } = apiLogic
  // The switch is exhaustive over StreamMessageName: a new message type fails to compile here.
  const kind: StreamMessageName = name
  switch (kind) {
    case 'snapshot': {
      // Anything may have changed while disconnected; the snapshot carries no data.
      dispatch(
        util.invalidateTags([
          'Projects',
          'Agents',
          'Skills',
          'Settings',
          'Events',
          'Runs',
          'RunDetail',
          'Anger',
          'ProjectChecks',
          'ProjectContext',
        ])
      )
      return
    }
    // Sent when a project is recorded or the machine config changes (a skip,
    // settings, the judge's state dir, context picks): any filtered view and
    // any open project page may differ. A CLI add or rm edits only a rules
    // file, which the stream does not watch.
    case 'projects': {
      dispatch(
        util.invalidateTags([
          'Projects',
          'Agents',
          'Skills',
          'Settings',
          'Events',
          'Runs',
          'Anger',
          'ProjectChecks',
          'ProjectContext',
        ])
      )
      return
    }
    // A delta can overlap a refetch already under way, so filtered lists are
    // refetched rather than merged.
    case 'event': {
      dispatch(util.invalidateTags(['Events', 'Anger']))
      return
    }
    case 'run': {
      const run = message as StreamMessages['run']
      // A known run comes again when its verdict lands, with its new summary.
      dispatch(
        util.updateQueryData('getJudgeRun', run.id, (draft) => {
          draft.summary = run.summary
        })
      )
      dispatch(util.invalidateTags(['Runs', 'Anger', { type: 'CheckerReview', id: run.id }]))
      return
    }
    case 'run_event': {
      const { runId, event } = message as StreamMessages['run_event']
      dispatch(
        util.updateQueryData('getJudgeRun', runId, (draft) => {
          draft.events.push(event)
        })
      )
      // An open checker review changes only with what the checkers find.
      const reviewChanged = event.type === 'finding' || event.type === 'verdict'
      dispatch(
        util.invalidateTags([
          'Runs',
          'Anger',
          ...(reviewChanged ? [{ type: 'CheckerReview' as const, id: runId }] : []),
        ])
      )
      return
    }
    case 'anger': {
      dispatch(util.invalidateTags(['Anger']))
      return
    }
    default: {
      const unhandled: never = kind
      logger.error('Unhandled stream message', unhandled)
    }
  }
}

const RECONNECT_DELAY_MS = 3000

// One EventSource for the whole app. On every (re)connect the server sends a
// snapshot first, and every cached query refetches.
export const useLiveStream = (): void => {
  const dispatch = useAppDispatch()

  useEffect(() => {
    let source: EventSource | null = null
    let timer: ReturnType<typeof setTimeout> | undefined

    const connect = () => {
      const current = new EventSource(STREAM_URL)
      source = current
      for (const name of MESSAGE_NAMES) {
        current.addEventListener(name, (event) => {
          const parsed = parseMessage(name, (event as MessageEvent<string>).data)
          if (parsed !== null) applyMessage(dispatch, name, parsed)
        })
      }
      // The browser retries a dropped stream itself; only a closed one needs a new connection.
      current.addEventListener('error', () => {
        logger.error('Live stream error')
        if (current.readyState === EventSource.CLOSED) {
          timer = setTimeout(connect, RECONNECT_DELAY_MS)
        }
      })
    }

    connect()
    return () => {
      clearTimeout(timer)
      source?.close()
    }
  }, [dispatch])
}
