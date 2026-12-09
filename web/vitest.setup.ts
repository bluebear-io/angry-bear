import '@testing-library/jest-dom/vitest'
import { cleanup } from '@testing-library/react'
import { afterAll, afterEach, beforeAll } from 'vitest'
import { server } from './src/test/server'

// Node's Request has no base URL; the app calls the relative `/api`, so resolve
// it against the jsdom origin the way a browser does.
const NodeRequest = globalThis.Request
globalThis.Request = class extends NodeRequest {
  constructor(input: RequestInfo | URL, init?: RequestInit) {
    super(typeof input === 'string' ? new URL(input, window.location.href).href : input, init)
  }
}

beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
afterEach(() => {
  server.resetHandlers()
  sessionStorage.clear()
  cleanup()
})
afterAll(() => server.close())

// jsdom does not implement scrolling; the router calls it on navigation.
window.scrollTo = () => {}
