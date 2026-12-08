import { PARENT_SESSION } from './consts'
import { location } from './utils'
import type { RunEvent, RunMeta } from '@api/apiTypes'
import type { Bubble, CheckerState, FlowState } from './types'

const initialState = (meta: RunMeta): FlowState => {
  const checkers = meta.checkers ?? []
  return {
    root: {
      label: 'Root judge',
      detail: `Split ${meta.branch} across ${checkers.length} checkers`,
      status: 'done',
      bubbles: [],
    },
    checkers: checkers.map((checker) => ({
      name: checker.aspect.name,
      skill: checker.skill,
      files: checker.files.length,
      status: 'waiting',
      bubbles: [],
    })),
    parent: {
      label: 'Parent judge',
      detail: "Weighs the checkers' findings and gives the verdict",
      status: 'waiting',
      bubbles: [],
    },
  }
}

const updateChecker = (
  state: FlowState,
  name: string | undefined,
  update: (checker: CheckerState) => CheckerState
): FlowState => ({
  ...state,
  checkers: state.checkers.map((checker) => (checker.name === name ? update(checker) : checker)),
})

const addBubble = (state: FlowState, event: RunEvent, bubble: Bubble): FlowState => {
  // The parent's events carry its session label once it has started; an aspect
  // could share the name, so before that the label means a checker.
  if (event.checker === PARENT_SESSION && state.parent.status !== 'waiting') {
    return { ...state, parent: { ...state.parent, bubbles: [...state.parent.bubbles, bubble] } }
  }
  return updateChecker(state, event.checker, (checker) => ({
    ...checker,
    bubbles: [...checker.bubbles, bubble],
  }))
}

const applyEvent = (state: FlowState, event: RunEvent): FlowState => {
  switch (event.type) {
    case 'checker_started':
      return updateChecker(state, event.checker, (checker) => ({ ...checker, status: 'running' }))
    case 'tool_use':
      return addBubble(state, event, {
        kind: 'tool',
        text: [event.tool, event.path].filter(Boolean).join(' '),
        at: event.at,
      })
    case 'text':
      return addBubble(state, event, { kind: 'text', text: event.text ?? '', at: event.at })
    case 'finding':
      return addBubble(state, event, {
        kind: 'finding',
        text: `${location(event.file ?? '', event.line)} ${event.summary ?? ''}`,
        severity: event.severity,
        at: event.at,
      })
    case 'checker_done':
      return updateChecker(state, event.checker, (checker) => ({
        ...checker,
        status: event.failed ? 'failed' : 'done',
        cost: event.cost,
        seconds: event.seconds,
        failure: event.failed ? event.reason : undefined,
      }))
    case 'parent_started':
      return { ...state, parent: { ...state.parent, status: 'running' } }
    case 'verdict': {
      const failed = event.verdict?.verdict === 'error'
      return {
        ...state,
        // A session still running when the verdict lands never finished.
        checkers: state.checkers.map((checker) =>
          checker.status === 'running' ? { ...checker, status: 'failed' } : checker
        ),
        parent:
          state.parent.status === 'running'
            ? { ...state.parent, status: failed ? 'failed' : 'done' }
            : state.parent,
        verdict: event.verdict,
      }
    }
    default: {
      const exhaustive: never = event.type
      return exhaustive
    }
  }
}

// A finished run and a live run go through the same fold, so replaying a run
// ends in exactly the state its live view reached.
export const buildFlowState = (meta: RunMeta, events: RunEvent[]): FlowState =>
  events.reduce(applyEvent, initialState(meta))
