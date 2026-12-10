export type ProjectRow = {
  key: string
  name: string
  lastHookAt: string
  agents: string[]
  skillCount: number
  skipped: boolean
  // A skip change for this project is in flight.
  pending?: boolean
}
