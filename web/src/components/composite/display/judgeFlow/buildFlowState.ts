import { PARENT_WHO } from './consts'
import { location, money, plural, repoPath, severityTone, toolText } from './utils'
import type { RunEvent, RunMeta } from '@api/apiTypes'
import type { Bubble, CheckerState, FlowState, ParentState, Tone, Violation } from './types'

const initialState = (meta: RunMeta): FlowState => {
  const checkers = meta.checkers ?? []
  const files = new Set(checkers.flatMap((checker) => checker.files.map((file) => file.path)))
  const skills = new Set(checkers.map((checker) => checker.skill))
  return {
    root: {
      status: 'running',
      says: `${plural(files.size, 'file')} fall under ${plural(skills.size, 'skill')}. Sending out ${plural(checkers.length, 'checker')}.`,
    },
    checkers: checkers.map((checker, index) => ({
      index,
      name: checker.aspect.name,
      skill: checker.skill,
      files: checker.files.map((file) => file.path),
      status: 'waiting',
      findings: [],
    })),
    parent: { status: 'waiting' },
    feed: [],
    fileCount: files.size,
    skillCount: skills.size,
  }
}

type Step = { state: FlowState; meta: RunMeta; event: RunEvent; seq: number }

const updateChecker = (
  state: FlowState,
  index: number,
  update: (checker: CheckerState) => CheckerState
): FlowState => ({
  ...state,
  checkers: state.checkers.map((checker) => (checker.index === index ? update(checker) : checker)),
})

const updateParent = (state: FlowState, update: (parent: ParentState) => ParentState) => ({
  ...state,
  parent: update(state.parent),
})

// Says something as the event's session: its checker's bubble, or the parent's.
const say = ({ state, event }: Step, bubble: Bubble | undefined): FlowState => {
  if (bubble === undefined) return state
  if (event.checkerIndex === undefined)
    return updateParent(state, (parent) => ({ ...parent, bubble }))
  return updateChecker(state, event.checkerIndex, (checker) => ({ ...checker, bubble }))
}

const who = (state: FlowState, event: RunEvent): string =>
  event.checkerIndex === undefined
    ? PARENT_WHO
    : (state.checkers[event.checkerIndex]?.name ?? event.checker ?? 'checker')

const log = (step: Step, text: string, tone: Tone): FlowState => ({
  ...step.state,
  feed: [
    ...step.state.feed,
    { seq: step.seq, at: step.event.at, who: who(step.state, step.event), text, tone },
  ],
})

// A tool use shows as a bubble only when it reads the repository; the judge's
// own patch of the change is outside the checkout.
const toolUse = (step: Step): FlowState => {
  const { event, meta, seq } = step
  const tool = event.tool ?? 'Tool'
  const path = event.path ? repoPath(meta.top, event.path) : undefined
  if (path !== undefined) {
    const text = toolText(tool, path)
    return log({ ...step, state: say(step, { text, tone: 'neutral', seq }) }, text, 'neutral')
  }
  const what = event.path?.endsWith('.patch') ? 'the change' : (event.path?.split('/').pop() ?? '')
  return log(step, toolText(tool, what).trim(), 'neutral')
}

const finding = (step: Step): FlowState => {
  const { event, seq } = step
  const found = {
    file: event.file ?? '',
    line: event.line,
    severity: event.severity,
    summary: event.summary ?? '',
  }
  const text = `${location(found.file, found.line)} ${found.summary}`
  const tone = severityTone(found.severity)
  let state = say(step, { text, tone, seq })
  if (event.checkerIndex !== undefined) {
    state = updateChecker(state, event.checkerIndex, (checker) => ({
      ...checker,
      findings: [...checker.findings, found],
    }))
  }
  return log({ ...step, state }, text, tone)
}

const checkerDone = (step: Step): FlowState => {
  const { event } = step
  const index = event.checkerIndex
  if (index === undefined) return step.state
  const state = updateChecker(step.state, index, (checker) => ({
    ...checker,
    status: event.failed ? 'failed' : 'done',
    cost: event.cost,
    seconds: event.seconds,
    failure: event.failed ? event.reason : undefined,
  }))
  const cost = event.cost === undefined ? '' : ` · ${money(event.cost)}`
  return event.failed
    ? log({ ...step, state }, `failed: ${event.reason ?? 'no reason given'}`, 'failed')
    : log({ ...step, state }, `done${cost} · ${event.seconds ?? 0} s`, 'neutral')
}

const verdictText = (verdict: NonNullable<RunEvent['verdict']>): [string, Tone] => {
  switch (verdict.verdict) {
    case 'pass':
      return ['Verdict: pass.', 'pass']
    case 'fail':
      return [`Verdict: fail, ${plural(verdict.violations?.length ?? 0, 'violation')}.`, 'block']
    case 'error':
      return [`Judge error: ${verdict.message ?? 'no reason given'}`, 'failed']
    default: {
      const exhaustive: never = verdict.verdict
      return exhaustive
    }
  }
}

// Whether a verdict's violation is the checker's: by its aspect when the
// judge set one, else by skill and file; the server joins its review the same way.
const violationOf = (checker: CheckerState, violation: Violation): boolean =>
  violation.aspect
    ? violation.aspect === checker.name
    : violation.skill === checker.skill && checker.files.includes(violation.file)

// Once the parent judge weighs the findings, those its verdict has no
// violation for at the same file and line are marked dropped.
const markDropped = (checker: CheckerState, violations: Violation[]): CheckerState => ({
  ...checker,
  findings: checker.findings.map((finding) => ({
    ...finding,
    dropped: !violations.some(
      (violation) =>
        violationOf(checker, violation) &&
        violation.file === finding.file &&
        (violation.line ?? 0) === (finding.line ?? 0)
    ),
  })),
})

const verdict = (step: Step): FlowState => {
  const { state, event } = step
  const failed = event.verdict?.verdict === 'error'
  const weighed = event.verdict !== undefined && !failed
  const checkerCost = state.checkers.reduce((sum, checker) => sum + (checker.cost ?? 0), 0)
  const parentRan = state.parent.status === 'running'
  const next: FlowState = {
    ...state,
    // A session still running when the verdict lands never finished.
    checkers: state.checkers.map((checker) => {
      const finished: CheckerState =
        checker.status === 'running' ? { ...checker, status: 'failed' } : checker
      return weighed ? markDropped(finished, event.verdict?.violations ?? []) : finished
    }),
    parent: parentRan
      ? {
          ...state.parent,
          status: failed ? 'failed' : 'done',
          // The verdict's cost is the run's total; the parent's own is what the checkers did not spend.
          cost: event.cost === undefined ? undefined : Math.max(event.cost - checkerCost, 0),
          seconds: state.parent.startedAt
            ? Math.round((Date.parse(event.at) - Date.parse(state.parent.startedAt)) / 1000)
            : undefined,
        }
      : state.parent,
    verdict: event.verdict,
  }
  if (!event.verdict) return next
  const [text, tone] = verdictText(event.verdict)
  return log({ ...step, state: next }, text, tone)
}

const applyEvent = (step: Step): FlowState => {
  const { state, event, seq } = step
  // The root judge planned the run before its first event.
  const started: FlowState = { ...state, root: { ...state.root, status: 'done' } }
  const current = { ...step, state: started }
  switch (event.type) {
    case 'checker_started': {
      if (event.checkerIndex === undefined) return started
      const checker = started.checkers[event.checkerIndex]
      const next = updateChecker(started, event.checkerIndex, (c) => ({ ...c, status: 'running' }))
      return log(
        { ...current, state: next },
        `starts on ${plural(checker?.files.length ?? 0, 'file')}`,
        'neutral'
      )
    }
    case 'tool_use':
      return toolUse(current)
    case 'text': {
      const text = event.text ?? ''
      return log(
        { ...current, state: say(current, { text, tone: 'neutral', seq }) },
        text,
        'neutral'
      )
    }
    case 'finding':
      return finding(current)
    case 'checker_done':
      return checkerDone(current)
    case 'parent_started': {
      const findings = started.checkers.reduce((sum, checker) => sum + checker.findings.length, 0)
      const next = updateParent(started, (parent) => ({
        ...parent,
        status: 'running',
        startedAt: event.at,
      }))
      return log(
        { ...current, state: next },
        `weighs ${plural(findings, 'finding')} from ${plural(started.checkers.length, 'checker')}`,
        'neutral'
      )
    }
    case 'verdict':
      return verdict(current)
    default: {
      const exhaustive: never = event.type
      return exhaustive
    }
  }
}

// A finished run and a live run go through the same fold, so replaying a run
// ends in exactly the state its live view reached.
export const buildFlowState = (meta: RunMeta, events: RunEvent[]): FlowState =>
  events.reduce((state, event, seq) => applyEvent({ state, meta, event, seq }), initialState(meta))
