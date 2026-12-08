import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { apiLogic } from '@api/apiLogic'
import { setToken } from '@store/session/sessionSlice'
import { makeStore } from '@store/store'
import { server } from '../test/server'

const rule = (skill: string, index: number, source = 'repo') => ({
  index,
  tool: 'Edit',
  path: '**/*.go',
  skill,
  agent: 'claude',
  source,
})

const newRule = { tool: 'Edit', path: '**/*.ts', skill: 'ts', agent: 'claude' }

const setup = async (initial = [rule('go', 0)]) => {
  server.use(http.get('/api/rules', () => HttpResponse.json({ data: initial })))
  const store = makeStore()
  store.dispatch(setToken('tok'))
  await store.dispatch(apiLogic.endpoints.getRules.initiate()).unwrap()
  const rules = () => apiLogic.endpoints.getRules.select()(store.getState()).data
  return { store, rules }
}

describe('rule mutations', () => {
  it('patches optimistically, then adopts the server list', async () => {
    const { store, rules } = await setup()
    let seen: { body: unknown; token: string | null } | undefined
    let release = () => {}
    const gate = new Promise<void>((resolve) => (release = resolve))
    server.use(
      http.post('/api/rules', async ({ request }) => {
        seen = { body: await request.json(), token: request.headers.get('X-Angry-Bear-Token') }
        await gate
        return HttpResponse.json({ data: [rule('go', 0), rule('ts', 1, 'repo')] })
      })
    )

    const pending = store.dispatch(
      apiLogic.endpoints.addRule.initiate({ rule: newRule, destination: 'repo' })
    )
    await new Promise((resolve) => setTimeout(resolve, 20))
    expect(rules()?.map((r) => r.skill)).toEqual(['go', 'ts'])

    release()
    await pending.unwrap()
    expect(rules()).toEqual([rule('go', 0), rule('ts', 1)])
    expect(seen).toEqual({ body: { rule: newRule, destination: 'repo' }, token: 'tok' })
  })

  it('rolls back an add when the server fails', async () => {
    const { store, rules } = await setup()
    server.use(
      http.post('/api/rules', () => HttpResponse.json({ error: 'saving rules' }, { status: 500 }))
    )

    const result = await store.dispatch(
      apiLogic.endpoints.addRule.initiate({ rule: newRule, destination: 'repo' })
    )

    expect(result.error).toMatchObject({ status: 500 })
    expect(rules()).toEqual([rule('go', 0)])
  })

  it('applies an update before the server answers', async () => {
    const { store, rules } = await setup()
    let release = () => {}
    const gate = new Promise<void>((resolve) => (release = resolve))
    server.use(
      http.put('/api/rules/0', async () => {
        await gate
        return HttpResponse.json({ data: [{ ...rule('ts', 0, 'machine') }] })
      })
    )

    const pending = store.dispatch(
      apiLogic.endpoints.updateRule.initiate({ index: 0, rule: newRule, destination: 'machine' })
    )
    await new Promise((resolve) => setTimeout(resolve, 20))
    expect(rules()).toEqual([{ ...newRule, index: 0, source: 'machine' }])

    release()
    await pending.unwrap()
    expect(rules()).toEqual([rule('ts', 0, 'machine')])
  })

  it('rolls back an update when the server fails', async () => {
    const { store, rules } = await setup()
    server.use(
      http.put('/api/rules/0', () => HttpResponse.json({ error: 'saving rules' }, { status: 500 }))
    )

    await store.dispatch(
      apiLogic.endpoints.updateRule.initiate({ index: 0, rule: newRule, destination: 'machine' })
    )

    expect(rules()).toEqual([rule('go', 0)])
  })

  it('removes and reindexes on delete, and rolls back when the server fails', async () => {
    const { store, rules } = await setup([rule('go', 0), rule('ts', 1), rule('py', 2)])
    let release = () => {}
    const gate = new Promise<void>((resolve) => (release = resolve))
    server.use(
      http.delete('/api/rules/1', async () => {
        await gate
        return HttpResponse.json({ error: 'saving rules' }, { status: 500 })
      })
    )

    const pending = store.dispatch(
      apiLogic.endpoints.deleteRule.initiate({ index: 1, destination: 'repo' })
    )
    await new Promise((resolve) => setTimeout(resolve, 20))
    expect(rules()?.map((r) => [r.index, r.skill])).toEqual([
      [0, 'go'],
      [1, 'py'],
    ])

    release()
    await pending
    expect(rules()?.map((r) => [r.index, r.skill])).toEqual([
      [0, 'go'],
      [1, 'ts'],
      [2, 'py'],
    ])
  })
})
