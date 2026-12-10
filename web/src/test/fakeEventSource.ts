type Listener = (event: MessageEvent<string>) => void

export class FakeEventSource {
  static instances: FakeEventSource[] = []

  static readonly CLOSED = 2

  closed = false
  readyState = 1
  private listeners = new Map<string, Listener[]>()

  readonly url: string

  constructor(url: string) {
    this.url = url
    FakeEventSource.instances.push(this)
  }

  addEventListener(name: string, listener: Listener) {
    this.listeners.set(name, [...(this.listeners.get(name) ?? []), listener])
  }

  close() {
    this.closed = true
    this.readyState = FakeEventSource.CLOSED
  }

  emit(name: string, data: unknown) {
    const payload = typeof data === 'string' ? data : JSON.stringify(data)
    for (const listener of this.listeners.get(name) ?? []) {
      listener(new MessageEvent(name, { data: payload }))
    }
  }
}
