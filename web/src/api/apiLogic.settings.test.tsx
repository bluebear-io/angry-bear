import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { apiLogic } from '@api/apiLogic'
import { makeStore } from '@store/store'
import { server } from '../test/server'
import type { FilterArg } from '@api/apiTypes'

const PROJECT = 'github.com/acme/api'
const ALL: FilterArg = { projects: [], agents: [], range: '24h' }

const config = (skillTtl: number) => ({
  skill_paths: [],
  state_ttl_hours: 24,
  skill_ttl_minutes: skillTtl,
  default_agent: '*',
  ignore_patterns: [],
})

describe('settings save', () => {
  it('refetches the other selections, the skills and the anger it can change', async () => {
    let machineTtl = 30
    let skillCalls = 0
    let angerCalls = 0
    server.use(
      http.get('/api/settings', ({ request }) => {
        const project = new URL(request.url).searchParams.get('project')
        return HttpResponse.json({
          data: { settings: config(machineTtl), editable_level: project ? 'project' : 'global' },
        })
      }),
      http.put('/api/settings', () => {
        machineTtl = 45
        return HttpResponse.json({ data: { settings: config(45), editable_level: 'global' } })
      }),
      http.get('/api/skills', () => {
        skillCalls += 1
        return HttpResponse.json({ data: [] })
      }),
      http.get('/api/anger', () => {
        angerCalls += 1
        return HttpResponse.json({ data: { score: 0, level: 'calm', next: 5 } })
      })
    )
    const store = makeStore()
    const { endpoints } = apiLogic
    const subscriptions = [
      store.dispatch(endpoints.getSettings.initiate({ projects: [] })),
      store.dispatch(endpoints.getSettings.initiate({ projects: [PROJECT] })),
      store.dispatch(endpoints.getSkills.initiate(ALL)),
      store.dispatch(endpoints.getAnger.initiate({ projects: [], agents: [] })),
    ]
    await Promise.all(subscriptions.map((subscription) => subscription.unwrap()))
    const projectTtl = () =>
      endpoints.getSettings.select({ projects: [PROJECT] })(store.getState()).data?.settings
        .skillTtlMinutes

    expect(projectTtl()).toBe(30)

    await store
      .dispatch(
        endpoints.updateSettings.initiate({
          projects: [],
          settings: {
            skillPaths: [],
            stateTtlHours: 24,
            skillTtlMinutes: 45,
            defaultAgent: '*',
            ignorePatterns: [],
          },
        })
      )
      .unwrap()

    await expect.poll(projectTtl).toBe(45)
    await expect.poll(() => skillCalls).toBe(2)
    // The judge's state dir decides which verdicts the anger counts.
    await expect.poll(() => angerCalls).toBe(2)
    for (const subscription of subscriptions) subscription.unsubscribe()
  })
})
