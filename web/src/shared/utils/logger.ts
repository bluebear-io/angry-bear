/* eslint-disable no-console -- the one sanctioned console sink */
// Call sites never touch `console` directly; swap the sink here.
export const logger = {
  error: (...args: unknown[]) => console.error(...args),
  warn: (...args: unknown[]) => console.warn(...args),
  info: (...args: unknown[]) => console.info(...args),
}
