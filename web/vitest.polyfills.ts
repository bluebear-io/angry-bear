// Runs before any module imports react-dom. Without AnimationEvent, React listens for
// webkitAnimationEnd instead of the animationend a browser fires.
class JsdomAnimationEvent extends Event {
  readonly animationName: string
  readonly elapsedTime: number
  readonly pseudoElement: string

  constructor(type: string, init: AnimationEventInit = {}) {
    super(type, init)
    this.animationName = init.animationName ?? ''
    this.elapsedTime = init.elapsedTime ?? 0
    this.pseudoElement = init.pseudoElement ?? ''
  }
}
window.AnimationEvent = JsdomAnimationEvent

// jsdom does not implement matchMedia; tests run with no media preference set.
window.matchMedia = (query: string): MediaQueryList => ({
  matches: false,
  media: query,
  onchange: null,
  addListener: () => {},
  removeListener: () => {},
  addEventListener: () => {},
  removeEventListener: () => {},
  dispatchEvent: () => false,
})

// jsdom lacks these element APIs; Radix Select calls them when it opens.
Element.prototype.scrollIntoView = () => {}
Element.prototype.hasPointerCapture = () => false
Element.prototype.releasePointerCapture = () => {}

// jsdom has no layout, so nothing ever resizes; the judge flow observes its nodes.
window.ResizeObserver = class {
  observe() {}
  unobserve() {}
  disconnect() {}
}
