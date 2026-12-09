import type { AngerEvent } from '@api/apiTypes'

const base: AngerEvent = {
  time: '10:42:07',
  action: 'ALLOW',
  project: 'angry-bear',
  key: 'github.com/bluebear-io/angry-bear',
  session: 'a1b2c3d4',
  agent: 'claude',
  tool: 'Edit',
  skill: 'go-coding-standards',
  path: 'internal/console/api.go',
  isBlock: false,
  isLoad: false,
  isExpire: false,
}

export const SAMPLE_EVENTS: AngerEvent[] = [
  base,
  { ...base, time: '10:42:19', action: 'BLOCK', isBlock: true, path: 'cmd/angry-bear/main.go' },
  { ...base, time: '10:43:02', action: 'LOAD', isLoad: true, tool: 'Skill', path: '' },
  { ...base, time: '10:51:40', action: 'EXPIRE', isExpire: true, tool: '', path: '' },
  {
    ...base,
    time: '10:52:11',
    path: 'services/deeply-nested-directory/another-nested-directory/generated/very_long_component_name.test.tsx',
  },
]
