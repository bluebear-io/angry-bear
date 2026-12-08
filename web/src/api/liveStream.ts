import { useEffect } from 'react'
import { apiLogic, MAX_CACHED_EVENTS } from '@api/apiLogic'
import { camelizeKeys } from '@api/utils/keys'
import { useAppDispatch } from '@store/hooks'
import { logger } from '@shared/utils/logger'
import type { StreamMessageName, StreamMessages } from '@api/apiTypes'
import type { AppDispatch } from '@store/hooks'

const STREAM_URL = '/api/stream'

const MESSAGE_NAMES = [
  'snapshot',
  'event',
  'skills',
  'run',
  'run_event',
  'anger',
] as const satisfies readonly StreamMessageName[]

const isObject = (value: unknown): value is object => typeof value === 'object' && value !== null

const hasString = (value: unknown, key: string): boolean =>
  isObject(value) && key in value && typeof (value as Record<string, unknown>)[key] === 'string'

// Cheap shape guards: enough to reject a message that would corrupt the cache.
const isValid: { [N in StreamMessageName]: (value: unknown) => boolean } = {
  snapshot: (v) =>
    isObject(v) &&
    ['skills', 'events', 'runs'].every((k) => Array.isArray((v as Record<string, unknown>)[k])) &&
    isObject((v as Record<string, unknown>).anger),
  event: (v) => isObject(v) && !Array.isArray(v),
  skills: (v) => Array.isArray(v),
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
      const snapshot = message as StreamMessages['snapshot']
      dispatch(
        util.upsertQueryEntries([
          { endpointName: 'getSkills', arg: undefined, value: snapshot.skills },
          { endpointName: 'getEvents', arg: undefined, value: snapshot.events },
          { endpointName: 'getJudgeRuns', arg: undefined, value: snapshot.runs },
          { endpointName: 'getAnger', arg: undefined, value: snapshot.anger },
        ])
      )
      // A run's events may have been missed while disconnected, and another tab
      // may have switched project: the snapshot does not carry rules, settings
      // or the project list.
      dispatch(util.invalidateTags(['RunDetail', 'ProjectState']))
      return
    }
    case 'event': {
      const event = message as StreamMessages['event']
      dispatch(
        util.updateQueryData('getEvents', undefined, (draft) => {
          draft.push(event)
          if (draft.length > MAX_CACHED_EVENTS) draft.splice(0, draft.length - MAX_CACHED_EVENTS)
        })
      )
      return
    }
    case 'skills': {
      const skills = message as StreamMessages['skills']
      dispatch(util.updateQueryData('getSkills', undefined, () => skills))
      return
    }
    case 'run': {
      const run = message as StreamMessages['run']
      // A known run comes again when its verdict lands, with its new summary.
      dispatch(
        util.updateQueryData('getJudgeRuns', undefined, (draft) => {
          const index = draft.findIndex((existing) => existing.id === run.id)
          if (index === -1) draft.unshift(run)
          else draft[index] = run
        })
      )
      dispatch(
        util.updateQueryData('getJudgeRun', run.id, (draft) => {
          draft.summary = run.summary
        })
      )
      return
    }
    case 'run_event': {
      const { runId, event } = message as StreamMessages['run_event']
      dispatch(
        util.updateQueryData('getJudgeRun', runId, (draft) => {
          draft.events.push(event)
        })
      )
      return
    }
    case 'anger': {
      const anger = message as StreamMessages['anger']
      dispatch(util.updateQueryData('getAnger', undefined, () => anger))
      return
    }
    default: {
      const unhandled: never = kind
      logger.error('Unhandled stream message', unhandled)
    }
  }
}

// One EventSource for the whole app. On every (re)connect the server sends a
// full snapshot first, which replaces the cached state before deltas apply.
const RECONNECT_DELAY_MS = 3000

// One EventSource for the whole app. On every (re)connect the server sends a
// full snapshot first, which replaces the cached state before deltas apply.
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
